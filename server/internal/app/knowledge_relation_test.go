package app_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestKnowledgeCustomRelationsAndViewerGuardHTTP(t *testing.T) {
	h := newHarness(t)
	admin := h.login("admin", "admin-pass-123")

	// Mom & child + viewer grandpa
	require.Equal(t, http.StatusCreated, h.do("POST", "/auth/register", "", map[string]string{"username": "mom_rel", "password": "mom-pass-123"}).Status)
	mom := h.login("mom_rel", "mom-pass-123")
	require.Equal(t, http.StatusCreated, h.do("POST", "/auth/register", "", map[string]string{"username": "gpa_rel", "password": "gpa-pass-123"}).Status)
	grandpa := h.login("gpa_rel", "gpa-pass-123")

	r := h.do("POST", "/family/children", mom, map[string]any{
		"username": "kid_rel", "display_name": "小宇", "relation_label": "妈妈", "age": 10, "learner_stage": "primary",
	})
	require.Equal(t, http.StatusCreated, r.Status, r.Error)
	kidID := decode[idOnly](t, r).ID

	r = h.do("POST", "/family/shares", mom, map[string]any{
		"target_user_id": kidID, "permission": "viewer", "default_relation_label": "爷爷",
	})
	require.Equal(t, http.StatusCreated, r.Status, r.Error)
	shareTok := decode[struct {
		Token string `json:"token"`
	}](t, r).Token
	require.Equal(t, http.StatusOK, h.do("POST", "/family/shares/accept", grandpa, map[string]any{"token": shareTok, "relation_label": "爷爷"}).Status)

	// Admin creates two public points
	r = h.do("POST", "/admin/knowledge/domains", admin, map[string]any{"name": "通用科学"})
	require.Equal(t, http.StatusCreated, r.Status, r.Error)
	pubDomID := decode[idOnly](t, r).ID
	r = h.do("POST", "/admin/knowledge/points", admin, map[string]any{"domain_id": pubDomID, "name": "基础代数"})
	require.Equal(t, http.StatusCreated, r.Status, r.Error)
	pubPt1 := decode[idOnly](t, r).ID
	r = h.do("POST", "/admin/knowledge/points", admin, map[string]any{"domain_id": pubDomID, "name": "函数图像"})
	require.Equal(t, http.StatusCreated, r.Status, r.Error)
	pubPt2 := decode[idOnly](t, r).ID

	// Mom creates custom point for child
	r = h.doActAs("POST", "/knowledge/custom/domains", mom, kidID, map[string]any{"name": "物理拓展"})
	require.Equal(t, http.StatusCreated, r.Status, r.Error)
	kidDomID := decode[idOnly](t, r).ID
	r = h.doActAs("POST", "/knowledge/custom/points", mom, kidID, map[string]any{"domain_id": kidDomID, "name": "匀加速运动"})
	require.Equal(t, http.StatusCreated, r.Status, r.Error)
	kidPtID := decode[idOnly](t, r).ID

	// Non-admin cannot create pure public-to-public relation
	assert.Equal(t, http.StatusForbidden, h.doActAs("POST", "/knowledge/custom/relations", mom, kidID, map[string]any{
		"source_id": pubPt1, "target_id": pubPt2, "type": "prerequisite",
	}).Status)

	// Mom (guardian) links public point -> child custom point
	r = h.doActAs("POST", "/knowledge/custom/relations", mom, kidID, map[string]any{
		"source_id": pubPt2, "target_id": kidPtID, "type": "prerequisite",
	})
	require.Equal(t, http.StatusCreated, r.Status, r.Error)
	relID := decode[idOnly](t, r).ID

	// Cycle closing is blocked
	assert.Equal(t, http.StatusUnprocessableEntity, h.doActAs("POST", "/knowledge/custom/relations", mom, kidID, map[string]any{
		"source_id": kidPtID, "target_id": pubPt2, "type": "prerequisite",
	}).Status)

	// Viewer cannot create or delete relations, but can view graph with id + editable metadata
	assert.Equal(t, http.StatusForbidden, h.doActAs("POST", "/knowledge/custom/relations", grandpa, kidID, map[string]any{
		"source_id": pubPt1, "target_id": kidPtID, "type": "related",
	}).Status)
	assert.Equal(t, http.StatusForbidden, h.doActAs("DELETE", fmt.Sprintf("/knowledge/custom/relations/%d", relID), grandpa, kidID, nil).Status)

	gRes := decode[struct {
		Links []struct {
			ID       uint64 `json:"id"`
			Source   uint64 `json:"source"`
			Target   uint64 `json:"target"`
			Type     string `json:"type"`
			Editable bool   `json:"editable"`
		} `json:"links"`
	}](t, h.doActAs("GET", "/knowledge/graph", grandpa, kidID, nil))
	var matched bool
	for _, l := range gRes.Links {
		if l.Source == pubPt2 && l.Target == kidPtID && l.Type == "prerequisite" {
			matched = true
			assert.Equal(t, relID, l.ID)
			assert.True(t, l.Editable)
		}
	}
	assert.True(t, matched)

	// Mom deletes the custom relation cleanly
	assert.Equal(t, http.StatusNoContent, h.doActAs("DELETE", fmt.Sprintf("/knowledge/custom/relations/%d", relID), mom, kidID, nil).Status)
}
