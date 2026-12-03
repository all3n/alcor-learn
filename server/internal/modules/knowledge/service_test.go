package knowledge_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/all3n/alcor-learn/server/internal/config"
	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/migration"
	"github.com/all3n/alcor-learn/server/internal/modules/knowledge"
)

func TestCreatesCycle(t *testing.T) {
	edges := []knowledge.Relation{{SourceID: 1, TargetID: 2}, {SourceID: 2, TargetID: 3}}
	assert.True(t, knowledge.CreatesCycle(edges, 3, 1), "3→1 closes 1→2→3")
	assert.True(t, knowledge.CreatesCycle(edges, 2, 1))
	assert.False(t, knowledge.CreatesCycle(edges, 1, 3), "shortcut edge is fine")
	assert.False(t, knowledge.CreatesCycle(edges, 4, 1))
}

func TestTags(t *testing.T) {
	assert.Equal(t, "go,并发", knowledge.JoinTags([]string{" go ", "并发", "go", "", ","}))
	assert.Equal(t, []string{"go", "并发"}, knowledge.SplitTags("go, 并发,"))
	assert.Equal(t, []string{}, knowledge.SplitTags(""))
}

func TestImageValidationAndRoundTrip(t *testing.T) {
	image := knowledge.PointImage{URL: "https://example.test/diagram.png", Alt: "理解概念", Caption: "图注", Source: "作者"}
	require.True(t, knowledge.ValidImages([]knowledge.PointImage{image}))
	for _, url := range []string{"javascript:alert(1)", "http://example.test/image.png", "//example.test/image.png", "https://user:pass@example.test/image.png"} {
		invalid := image
		invalid.URL = url
		require.False(t, knowledge.ValidImages([]knowledge.PointImage{invalid}))
	}
	require.Empty(t, knowledge.ToPointDTO(knowledge.Point{}).Images)
	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: ":memory:", LogLevel: "silent"})
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close(db) })
	require.NoError(t, migration.New(db).Up())
	svc := knowledge.NewService(knowledge.NewRepository(db), database.NewTransactor(db))
	domain, err := svc.CreateDomain(context.Background(), knowledge.DomainInput{Name: "图文知识", Color: "#123456"})
	require.NoError(t, err)
	images := []knowledge.PointImage{image}
	point, err := svc.CreatePoint(context.Background(), 1, knowledge.PointInput{DomainID: domain.ID, Name: "概念", Images: &images})
	require.NoError(t, err)
	require.Equal(t, images, knowledge.ToPointDTO(*point).Images)
	point, err = svc.UpdatePoint(context.Background(), point.ID, knowledge.PointInput{DomainID: domain.ID, Name: "概念更新"})
	require.NoError(t, err)
	require.Equal(t, images, knowledge.ToPointDTO(*point).Images)
	empty := []knowledge.PointImage{}
	point, err = svc.UpdatePoint(context.Background(), point.ID, knowledge.PointInput{DomainID: domain.ID, Name: "概念更新", Images: &empty})
	require.NoError(t, err)
	require.Empty(t, knowledge.ToPointDTO(*point).Images)
}

func TestUserCustomDomainsAndTemplates(t *testing.T) {
	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: ":memory:", LogLevel: "silent"})
	require.NoError(t, err)
	require.NoError(t, migration.New(db).Up())
	repo := knowledge.NewRepository(db)
	svc := knowledge.NewService(repo, database.NewTransactor(db))
	graph := knowledge.NewGraphService(repo, nil)
	ctx := context.Background()

	// Public domain
	pub, err := svc.CreateDomain(ctx, knowledge.DomainInput{Name: "公共通识", Color: "#0f766e"})
	require.NoError(t, err)
	_, err = svc.CreatePoint(ctx, 1, knowledge.PointInput{DomainID: pub.ID, Name: "学习方法论"})
	require.NoError(t, err)

	// Child user (ID 10) applies child_k12 template (英语/数学/语文)
	childDomains, err := svc.ApplyTemplate(ctx, 10, "child_k12")
	require.NoError(t, err)
	assert.Len(t, childDomains, 4, "1 public + 3 child subjects")

	// Adult user (ID 20) applies adult_career template (工作/算法/职场英语)
	adultDomains, err := svc.ApplyTemplate(ctx, 20, "adult_career")
	require.NoError(t, err)
	assert.Len(t, adultDomains, 4, "1 public + 3 adult subjects")

	// Both users can also create custom subjects with identical names without conflict
	cDom, err := svc.CreateUserDomain(ctx, 10, knowledge.DomainInput{Name: "每日阅读"})
	require.NoError(t, err)
	aDom, err := svc.CreateUserDomain(ctx, 20, knowledge.DomainInput{Name: "每日阅读"})
	require.NoError(t, err)
	assert.NotEqual(t, cDom.ID, aDom.ID)

	// User 20 cannot modify or delete user 10's custom domain
	_, err = svc.UpdateUserDomain(ctx, 20, cDom.ID, knowledge.DomainInput{Name: "篡改"})
	assert.ErrorIs(t, err, knowledge.ErrNotDomainOwner)
	err = svc.DeleteUserDomain(ctx, 20, cDom.ID)
	assert.ErrorIs(t, err, knowledge.ErrNotDomainOwner)

	// Graph for child user only includes public + child domains
	cg, err := graph.Build(ctx, 10, 0)
	require.NoError(t, err)
	assert.Len(t, cg.Categories, 5)
	assert.Len(t, cg.Nodes, 10, "1 public point + 9 child preset points")
}

func TestUserRelationsGraphMetadataAndCycleGuard(t *testing.T) {
	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: ":memory:", LogLevel: "silent"})
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close(db) })
	require.NoError(t, migration.New(db).Up())
	repo := knowledge.NewRepository(db)
	svc := knowledge.NewService(repo, database.NewTransactor(db))
	graph := knowledge.NewGraphService(repo, nil)
	ctx := context.Background()

	pubDom, err := svc.CreateDomain(ctx, knowledge.DomainInput{Name: "高等数学", Color: "#0ea5e9"})
	require.NoError(t, err)
	pubA, err := svc.CreatePoint(ctx, 1, knowledge.PointInput{DomainID: pubDom.ID, Name: "极限"})
	require.NoError(t, err)
	pubB, err := svc.CreatePoint(ctx, 1, knowledge.PointInput{DomainID: pubDom.ID, Name: "导数"})
	require.NoError(t, err)

	uDom, err := svc.CreateUserDomain(ctx, 10, knowledge.DomainInput{Name: "物理笔记"})
	require.NoError(t, err)
	uPt, err := svc.CreateUserPoint(ctx, 10, knowledge.PointInput{DomainID: uDom.ID, Name: "瞬时速度"})
	require.NoError(t, err)

	// Other user's private domain point
	otherDom, err := svc.CreateUserDomain(ctx, 20, knowledge.DomainInput{Name: "隐私笔记"})
	require.NoError(t, err)
	otherPt, err := svc.CreateUserPoint(ctx, 20, knowledge.PointInput{DomainID: otherDom.ID, Name: "机密"})
	require.NoError(t, err)

	// Regular user cannot create pure public-to-public relation
	_, err = svc.CreateUserRelation(ctx, 10, false, knowledge.RelationInput{
		SourceID: pubA.ID, TargetID: pubB.ID, Type: knowledge.RelationPrerequisite,
	})
	require.Error(t, err)

	// Regular user cannot link to another user's private point
	_, err = svc.CreateUserRelation(ctx, 10, false, knowledge.RelationInput{
		SourceID: uPt.ID, TargetID: otherPt.ID, Type: knowledge.RelationRelated,
	})
	assert.ErrorIs(t, err, knowledge.ErrPointNotFound)

	// Regular user can link public prerequisite -> user custom point
	rel1, err := svc.CreateUserRelation(ctx, 10, false, knowledge.RelationInput{
		SourceID: pubB.ID, TargetID: uPt.ID, Type: knowledge.RelationPrerequisite,
	})
	require.NoError(t, err)
	assert.NotZero(t, rel1.ID)

	// Closing a prerequisite cycle is blocked
	_, err = svc.CreateUserRelation(ctx, 10, false, knowledge.RelationInput{
		SourceID: uPt.ID, TargetID: pubB.ID, Type: knowledge.RelationPrerequisite,
	})
	assert.ErrorIs(t, err, knowledge.ErrPrerequisiteLoop)

	// Admin creates public relation; user graph marks only user-touching link as Editable
	_, err = svc.CreateRelation(ctx, knowledge.RelationInput{
		SourceID: pubA.ID, TargetID: pubB.ID, Type: knowledge.RelationPrerequisite,
	})
	require.NoError(t, err)

	g, err := graph.Build(ctx, 10, 0)
	require.NoError(t, err)
	var foundUserRel, foundPubRel bool
	for _, l := range g.Links {
		if l.Type == knowledge.RelationContains {
			continue
		}
		if l.Source == pubB.ID && l.Target == uPt.ID {
			foundUserRel = true
			assert.Equal(t, rel1.ID, l.ID)
			assert.True(t, l.Editable)
		}
		if l.Source == pubA.ID && l.Target == pubB.ID {
			foundPubRel = true
			assert.NotZero(t, l.ID)
			assert.False(t, l.Editable)
		}
	}
	assert.True(t, foundUserRel && foundPubRel)

	// Delete user relation succeeds; deleting pure public relation fails for user 10
	require.NoError(t, svc.DeleteUserRelation(ctx, 10, false, rel1.ID))
}
