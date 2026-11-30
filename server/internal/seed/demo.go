// Package seed writes demo data through the public services, so seeded
// data obeys exactly the same validation rules as API input.
package seed

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand"
	"time"

	"github.com/all3n/alcor-learn/server/internal/app"
	"github.com/all3n/alcor-learn/server/internal/modules/knowledge"
	"github.com/all3n/alcor-learn/server/internal/modules/learning"
	"github.com/all3n/alcor-learn/server/internal/modules/mastery"
)

type demoPoint struct {
	name, parent, summary string
	difficulty            int
	tags                  []string
}

type demoDomain struct {
	name, desc, color string
	points            []demoPoint
	prereqs           [][2]string // source → target
}

var demo = []demoDomain{
	{
		name: "Go 语言", desc: "Go 语法、并发模型与工程实践", color: "#00ADD8",
		points: []demoPoint{
			{"基础语法", "", "变量、类型、流程控制、函数", 1, []string{"基础"}},
			{"切片与映射", "基础语法", "slice 扩容机制、map 实现", 2, []string{"基础", "数据结构"}},
			{"接口", "基础语法", "隐式实现、类型断言、空接口", 2, []string{"类型系统"}},
			{"泛型", "接口", "类型参数与约束", 3, []string{"类型系统"}},
			{"Goroutine", "", "轻量级线程与调度模型 GMP", 3, []string{"并发"}},
			{"Channel", "Goroutine", "CSP 通信、缓冲与关闭语义", 3, []string{"并发"}},
			{"Context", "Goroutine", "取消传播与超时控制", 3, []string{"并发"}},
			{"错误处理", "基础语法", "error 包装、errors.Is/As", 2, []string{"工程"}},
		},
		prereqs: [][2]string{{"基础语法", "Goroutine"}, {"接口", "泛型"}, {"Goroutine", "Channel"}, {"Channel", "Context"}},
	},
	{
		name: "分布式系统", desc: "一致性、复制与容错", color: "#7C5CFF",
		points: []demoPoint{
			{"CAP 定理", "", "一致性、可用性、分区容忍的权衡", 2, []string{"理论"}},
			{"一致性模型", "", "线性一致、顺序一致、最终一致", 3, []string{"理论"}},
			{"Raft", "一致性模型", "领导选举、日志复制、安全性", 4, []string{"共识"}},
			{"分布式事务", "", "2PC、Saga、TCC", 4, []string{"事务"}},
			{"服务发现", "", "注册中心与健康检查", 2, []string{"微服务"}},
		},
		prereqs: [][2]string{{"CAP 定理", "一致性模型"}, {"一致性模型", "Raft"}, {"一致性模型", "分布式事务"}},
	},
	{
		name: "数据结构与算法", desc: "常用数据结构与算法范式", color: "#FF8A3D",
		points: []demoPoint{
			{"复杂度分析", "", "时间与空间复杂度", 1, []string{"基础"}},
			{"哈希表", "", "冲突解决与负载因子", 2, []string{"数据结构"}},
			{"二叉树", "", "遍历、平衡树", 2, []string{"数据结构"}},
			{"图论基础", "", "BFS、DFS、拓扑排序", 3, []string{"图"}},
			{"动态规划", "", "状态定义与转移", 4, []string{"范式"}},
		},
		prereqs: [][2]string{{"复杂度分析", "动态规划"}, {"二叉树", "图论基础"}},
	},
	{
		name: "前端工程", desc: "React 与现代前端工具链", color: "#F25C8A",
		points: []demoPoint{
			{"TypeScript", "", "类型系统与泛型", 2, []string{"语言"}},
			{"React Hooks", "", "useState、useEffect、自定义 Hook", 3, []string{"React"}},
			{"状态管理", "React Hooks", "Context、Zustand、服务端状态", 3, []string{"React"}},
			{"构建工具", "", "Vite、Tree-shaking、代码分割", 2, []string{"工程"}},
		},
		prereqs: [][2]string{{"TypeScript", "React Hooks"}},
	},
}

// Demo seeds the demo knowledge base and study history for username.
// It is a no-op when any domain already exists.
func Demo(ctx context.Context, svc app.Services, username string, logger *slog.Logger) error {
	existing, err := svc.Knowledge.ListDomains(ctx)
	if err != nil {
		return err
	}
	if len(existing) > 0 {
		logger.Info("seed skipped: knowledge domains already exist")
		return nil
	}
	owner, err := svc.Users.GetByUsername(ctx, username)
	if err != nil {
		return fmt.Errorf("seed: user %q: %w", username, err)
	}

	ids := map[string]uint64{}
	var all []uint64
	for i, d := range demo {
		dom, err := svc.Knowledge.CreateDomain(ctx, knowledge.DomainInput{Name: d.name, Description: d.desc, Color: d.color, SortOrder: i})
		if err != nil {
			return fmt.Errorf("domain %s: %w", d.name, err)
		}
		for _, p := range d.points {
			in := knowledge.PointInput{DomainID: dom.ID, Name: p.name, Summary: p.summary, Difficulty: p.difficulty, Tags: p.tags}
			if p.parent != "" {
				pid := ids[p.parent]
				in.ParentID = &pid
			}
			pt, err := svc.Knowledge.CreatePoint(ctx, owner.ID, in)
			if err != nil {
				return fmt.Errorf("point %s: %w", p.name, err)
			}
			ids[p.name] = pt.ID
			all = append(all, pt.ID)
		}
		for _, e := range d.prereqs {
			if _, err := svc.Knowledge.CreateRelation(ctx, knowledge.RelationInput{
				SourceID: ids[e[0]], TargetID: ids[e[1]], Type: knowledge.RelationPrerequisite,
			}); err != nil {
				return fmt.Errorf("relation %s→%s: %w", e[0], e[1], err)
			}
		}
	}
	if _, err := svc.Knowledge.CreateRelation(ctx, knowledge.RelationInput{
		SourceID: ids["Goroutine"], TargetID: ids["一致性模型"], Type: knowledge.RelationRelated,
	}); err != nil {
		return err
	}

	// Deterministic pseudo-random study history over the last 90 days.
	rng := rand.New(rand.NewSource(42))
	now := time.Now()
	types := []string{learning.TypeReading, learning.TypeVideo, learning.TypePractice, learning.TypeCourse, learning.TypeProject}
	logs := 0
	for day := 90; day >= 0; day-- {
		if rng.Float64() < 0.35 {
			continue
		}
		at := now.AddDate(0, 0, -day).Add(-time.Duration(rng.Intn(6)) * time.Hour)
		pid := all[rng.Intn(len(all))]
		if _, err := svc.Learning.Create(ctx, owner.ID, learning.LogInput{
			Title: fmt.Sprintf("学习笔记 #%d", logs+1), Type: types[rng.Intn(len(types))],
			DurationMinutes: 15 + rng.Intn(10)*10, StudiedAt: &at,
			Content: "演示数据：记录学习要点与疑问。", PointIDs: []uint64{pid},
		}); err != nil {
			return err
		}
		logs++
	}

	// Assess roughly 70% of points with 1–4 assessments each, oldest first.
	sources := []string{mastery.SourceSelf, mastery.SourceQuiz, mastery.SourcePractice, mastery.SourceReview}
	assessments := 0
	for _, pid := range all {
		if rng.Float64() < 0.3 {
			continue
		}
		n := 1 + rng.Intn(4)
		base := 50 + rng.Float64()*35
		for k := range n {
			// Spread assessments ~12 days apart, the latest within the last week.
			at := now.AddDate(0, 0, -((n-1-k)*12 + rng.Intn(7)))
			score := min(100, base+float64(k)*8+rng.Float64()*10)
			if _, err := svc.Mastery.Assess(ctx, owner.ID, mastery.AssessInput{
				PointID: pid, Source: sources[rng.Intn(len(sources))], Score: &score, AssessedAt: &at,
			}); err != nil {
				return err
			}
			assessments++
		}
	}
	logger.Info("demo data seeded", "domains", len(demo), "points", len(all), "logs", logs, "assessments", assessments)
	return nil
}
