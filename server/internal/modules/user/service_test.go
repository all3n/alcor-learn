package user_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/all3n/alcor-learn/server/internal/config"
	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/migration"
	"github.com/all3n/alcor-learn/server/internal/modules/user"
)

func newTestService(t *testing.T) user.Service {
	t.Helper()
	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: ":memory:", LogLevel: "silent"})
	require.NoError(t, err)
	require.NoError(t, migration.New(db).Up())
	return user.NewService(user.NewRepository(db), database.NewTransactor(db))
}

func TestProfileChildAndShareLinks(t *testing.T) {
	ctx := context.Background()
	svc := newTestService(t)

	// 1. Create parent account with profile fields.
	age35 := 35
	parent, err := svc.Create(ctx, user.CreateInput{
		Username:     "parent_zhang",
		Password:     "parent-pass-123",
		DisplayName:  "张爸爸",
		Age:          &age35,
		LearnerStage: user.StageAdult,
		GradeOrTitle: "架构师",
		LearningGoal: "深入分布式系统与职场英语",
		FocusTopics:  []string{"algorithm", "english"},
	})
	require.NoError(t, err)
	parentDTO := user.ToDTO(*parent)
	assert.Equal(t, 35, *parentDTO.Age)
	assert.Equal(t, user.StageAdult, parentDTO.LearnerStage)
	assert.Equal(t, []string{"algorithm", "english"}, parentDTO.FocusTopics)
	assert.True(t, parentDTO.HasPassword)

	// 2. Create a passwordless managed child account.
	age8 := 8
	child, rel, err := svc.CreateChild(ctx, parent.ID, user.CreateChildInput{
		Username:      "xiaoming",
		DisplayName:   "小明",
		RelationLabel: "爸爸",
		Age:           &age8,
		LearnerStage:  user.StagePrimary,
		GradeOrTitle:  "二年级",
		LearningGoal:  "每天坚持英语听力和数学思维",
		FocusTopics:   []string{"english", "math", "chinese"},
	})
	require.NoError(t, err)
	require.NotNil(t, rel)
	childDTO := user.ToDTO(*child)
	assert.False(t, childDTO.HasPassword)
	assert.Equal(t, parent.ID, *childDTO.ManagedByUserID)

	// Managed child without password cannot log in directly yet.
	_, err = svc.Authenticate(ctx, "xiaoming", "any-pass")
	assert.ErrorIs(t, err, user.ErrNoPasswordSet)

	// 3. Guardian sets a password and updates child profile.
	newGoal := "掌握小学英语、数学、语文核心知识"
	newPass := "xiaoming-123"
	updatedChild, err := svc.UpdateChild(ctx, parent.ID, child.ID, user.UpdateChildInput{
		ProfileInput: user.ProfileInput{LearningGoal: &newGoal},
		Password:     &newPass,
	})
	require.NoError(t, err)
	assert.True(t, updatedChild.HasPassword())
	_, err = svc.Authenticate(ctx, "xiaoming", "xiaoming-123")
	require.NoError(t, err)

	// 4. Create another family member (grandma) and share child via link.
	grandma, err := svc.Create(ctx, user.CreateInput{
		Username:    "grandma_li",
		Password:    "grandma-123",
		DisplayName: "李外婆",
	})
	require.NoError(t, err)

	// Before accepting share link, grandma cannot switch to child perspective.
	_, err = svc.ResolveActAs(ctx, grandma.Principal(), child.ID)
	assert.ErrorIs(t, err, user.ErrNotLinked)

	link, err := svc.CreateShareLink(ctx, parent.ID, user.CreateShareLinkInput{
		TargetUserID:         child.ID,
		Permission:           user.PermissionViewer,
		DefaultRelationLabel: "外婆",
		MaxUses:              1,
		ExpiresInHours:       24,
	})
	require.NoError(t, err)
	assert.True(t, link.Active)

	preview, err := svc.PreviewShareLink(ctx, link.Token)
	require.NoError(t, err)
	assert.Equal(t, "小明", preview.TargetDisplayName)
	assert.Equal(t, user.PermissionViewer, preview.Permission)

	// Self-accept is rejected.
	_, err = svc.AcceptShareLink(ctx, child.ID, user.AcceptShareLinkInput{Token: link.Token})
	assert.ErrorIs(t, err, user.ErrSelfShareLink)

	// Grandma accepts link.
	linked, err := svc.AcceptShareLink(ctx, grandma.ID, user.AcceptShareLinkInput{
		Token:         link.Token,
		RelationLabel: "外婆",
	})
	require.NoError(t, err)
	assert.Equal(t, child.ID, linked.User.ID)
	assert.Equal(t, user.PermissionViewer, linked.Permission)

	// Link reached max_uses=1, so second accept fails.
	uncle, err := svc.Create(ctx, user.CreateInput{Username: "uncle_wang", Password: "uncle-pass-123"})
	require.NoError(t, err)
	_, err = svc.AcceptShareLink(ctx, uncle.ID, user.AcceptShareLinkInput{Token: link.Token})
	assert.ErrorIs(t, err, user.ErrShareLinkExpired)

	// Grandma can now ResolveActAs with viewer permission (read-only).
	actAsPrincipal, err := svc.ResolveActAs(ctx, grandma.Principal(), child.ID)
	require.NoError(t, err)
	assert.Equal(t, child.ID, actAsPrincipal.UserID)
	assert.Equal(t, grandma.ID, actAsPrincipal.ActorID)
	assert.Equal(t, user.PermissionViewer, actAsPrincipal.ActAsPermission)
	assert.False(t, actAsPrincipal.CanWrite())

	// Grandma (viewer) cannot modify child profile or create share links for child.
	_, err = svc.UpdateChild(ctx, grandma.ID, child.ID, user.UpdateChildInput{})
	assert.ErrorIs(t, err, user.ErrNotGuardian)
	_, err = svc.CreateShareLink(ctx, grandma.ID, user.CreateShareLinkInput{TargetUserID: child.ID, Permission: user.PermissionViewer})
	assert.ErrorIs(t, err, user.ErrNotGuardian)

	// Parent (guardian) can ResolveActAs with write permission.
	parentActAs, err := svc.ResolveActAs(ctx, parent.Principal(), child.ID)
	require.NoError(t, err)
	assert.True(t, parentActAs.CanWrite())

	// Parent can see both child and co-authorized grandma in ListLinkedAccounts.
	parentLinks, err := svc.ListLinkedAccounts(ctx, parent.ID)
	require.NoError(t, err)
	assert.Len(t, parentLinks, 2)

	// Parent can revoke a share link and remove grandma's relation.
	link2, err := svc.CreateShareLink(ctx, parent.ID, user.CreateShareLinkInput{
		TargetUserID: child.ID,
		Permission:   user.PermissionGuardian,
	})
	require.NoError(t, err)
	require.NoError(t, svc.RevokeShareLink(ctx, parent.ID, link2.ID))
	_, err = svc.AcceptShareLink(ctx, uncle.ID, user.AcceptShareLinkInput{Token: link2.Token})
	assert.ErrorIs(t, err, user.ErrShareLinkExpired)

	require.NoError(t, svc.RemoveRelation(ctx, parent.ID, linked.RelationID))
	_, err = svc.ResolveActAs(ctx, grandma.Principal(), child.ID)
	assert.ErrorIs(t, err, user.ErrNotLinked)
}
