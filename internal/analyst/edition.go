package analyst

// These are our own learning objectives, keyed to the published section numbers.
// For the last five domains chapter references are suggested reading. Their
// subtopics do not introduce fictitious examination section numbers.
func publicTargets() []Target {
	return []Target{
		{ID: "k1-1", Area: "K1", Ref: "1.1", Goal: "比较计算机部件的分工", Textbook: "3.1"},
		{ID: "k1-2", Area: "K1", Ref: "1.2", Goal: "追踪缓存命中与替换", Textbook: "3.2"},
		{ID: "k1-3", Area: "K1", Ref: "1.3", Goal: "判断数据传输方式", Textbook: "3.3"},
		{ID: "k1-4", Area: "K1", Ref: "1.4", Goal: "解释指令寻址", Textbook: "3.4"},
		{ID: "k1-5", Area: "K1", Ref: "1.5", Goal: "区分多处理机组织", Textbook: "3.5"},
		{ID: "k1-6", Area: "K1", Ref: "1.6", Goal: "判断进程资源等待", Textbook: "3.6"},
		{ID: "k2-1", Area: "K2", Ref: "2.1", Goal: "计算网络传输开销", Textbook: "4.1"},
		{ID: "k2-2", Area: "K2", Ref: "2.2", Goal: "追踪域名解析与请求链", Textbook: "4.2"},
		{ID: "k2-3", Area: "K2", Ref: "2.3", Goal: "区分网段和转发设备", Textbook: "4.3"},
		{ID: "k2-4", Area: "K2", Ref: "2.4", Goal: "规划网络冗余", Textbook: "4.4"},
		{ID: "k2-5", Area: "K2", Ref: "2.5", Goal: "识别分布式协调边界", Textbook: "4.5", Needs: []string{"k2-2"}},
		{ID: "k2-6", Area: "K2", Ref: "2.6", Goal: "应用消息中间件", Textbook: "4.6"},
		{ID: "k2-7", Area: "K2", Ref: "2.7", Goal: "读懂服务接口契约", Textbook: "4.7"},
		{ID: "k2-8", Area: "K2", Ref: "2.8", Goal: "选择云服务层次", Textbook: "4.8"},
		{ID: "k3-1", Area: "K3", Ref: "3.1", Goal: "辨认数据库管理职责", Textbook: "5.1"},
		{ID: "k3-2", Area: "K3", Ref: "3.2", Goal: "用关系运算筛选数据", Textbook: "5.2"},
		{ID: "k3-4", Area: "K3", Ref: "3.4", Goal: "从订单建立关系模型", Textbook: "5.4", Needs: []string{"dfd"}},
		{ID: "k3-5", Area: "K3", Ref: "3.5", Goal: "选择数据分片策略", Textbook: "5.5", Needs: []string{"k3-4"}},
		{ID: "k3-6", Area: "K3", Ref: "3.6", Goal: "识别事实与维度", Textbook: "5.6", Needs: []string{"k3-4"}},
		{ID: "k3-7", Area: "K3", Ref: "3.7", Goal: "区分挖掘任务", Textbook: "5.7"},
		{ID: "k3-8", Area: "K3", Ref: "3.8", Goal: "选择非关系数据模型", Textbook: "5.8"},
		{ID: "k4-1", Area: "K4", Ref: "4.1", Goal: "识别信息化价值", Textbook: "6.1"},
		{ID: "k4-2", Area: "K4", Ref: "4.2", Goal: "明确信息资源归属", Textbook: "6.2"},
		{ID: "k4-3", Area: "K4", Ref: "4.3", Goal: "安排企业信息化建设顺序", Textbook: "6.3"},
		{ID: "k4-4", Area: "K4", Ref: "4.4", Goal: "区分企业应用职责", Textbook: "6.4"},
		{ID: "k4-5", Area: "K4", Ref: "4.5", Goal: "检查交易各环节", Textbook: "6.5"},
		{ID: "k4-6", Area: "K4", Ref: "4.6", Goal: "划分政务服务对象", Textbook: "6.6"},
		{ID: "k4-7", Area: "K4", Ref: "4.7", Goal: "消除采购流程的重复输入", Textbook: "6.7"},
		{ID: "k4-8", Area: "K4", Ref: "4.8", Goal: "选择企业集成模式", Textbook: "6.8", Needs: []string{"k4-7"}},
		{ID: "k5-1", Area: "K5", Ref: "5.1", Goal: "判断阶段交付物", Textbook: "7.1"},
		{ID: "k5-2", Area: "K5", Ref: "5.2", Goal: "选开发过程模型", Textbook: "7.2"},
		{ID: "k5-3", Area: "K5", Ref: "5.3", Goal: "区分工程工具定位", Textbook: "7.3"},
		{ID: "k5-4", Area: "K5", Ref: "5.4", Goal: "评估过程改进措施", Textbook: "7.4"},
		{ID: "k5-5", Area: "K5", Ref: "5.5", Goal: "选择复用或再工程", Textbook: "7.5"},
		{ID: "k5-6", Area: "K5", Ref: "5.6", Goal: "划分产品线共性与变点", Textbook: "7.6"},
		{ID: "k5-7", Area: "K5", Ref: "5.7", Goal: "验证订单状态转换", Textbook: "7.7", Needs: []string{"k5-1"}},
		{ID: "k5-8", Area: "K5", Ref: "5.8", Goal: "用形式化约束检验规格", Textbook: "7.8"},
		{ID: "k6-1", Area: "K6", Ref: "6.1", Goal: "区分项目与日常运营", Textbook: "8.1"},
		{ID: "k6-2", Area: "K6", Ref: "6.2", Goal: "划分工作范围", Textbook: "8.2"},
		{ID: "k6-3", Area: "K6", Ref: "6.3", Goal: "判断关键路径及工期", Textbook: "8.3", Needs: []string{"k6-2"}},
		{ID: "k6-4", Area: "K6", Ref: "6.4", Goal: "核对进度与成本偏差", Textbook: "8.4"},
		{ID: "k6-5", Area: "K6", Ref: "6.5", Goal: "控制配置基线", Textbook: "8.5"},
		{ID: "k6-6", Area: "K6", Ref: "6.6", Goal: "区分质量保证与控制", Textbook: "8.6"},
		{ID: "k6-7", Area: "K6", Ref: "6.7", Goal: "明确团队职责", Textbook: "8.7"},
		{ID: "k6-8", Area: "K6", Ref: "6.8", Goal: "选择风险应对措施", Textbook: "8.8"},
		{ID: "k6-9", Area: "K6", Ref: "6.9", Goal: "识别项目文档用途", Textbook: "8.9"},
		{ID: "k7-1", Area: "K7", Ref: "7.1", Goal: "识别系统防护层次", Textbook: "9.1"},
		{ID: "k7-2", Area: "K7", Ref: "7.2", Goal: "按数据敏感度选择保护措施", Textbook: "9.2"},
		{ID: "k7-3", Area: "K7", Ref: "7.3", Goal: "规划网络区域隔离", Textbook: "9.3"},
		{ID: "k7-4", Area: "K7", Ref: "7.4", Goal: "检查最小权限", Textbook: "9.4"},
		{ID: "k7-5", Area: "K7", Ref: "7.5", Goal: "区分恢复时间与数据损失上限", Textbook: "9.5", Needs: []string{"k7-1"}},
		{ID: "k7-6", Area: "K7", Ref: "7.6", Goal: "选择安全管理措施", Textbook: "9.6"},
		{ID: "k7-7", Area: "K7", Ref: "7.7", Goal: "计算串并联可靠度", Textbook: "9.7"},
		{ID: "k7-8", Area: "K7", Ref: "7.8", Goal: "选择冗余方式", Textbook: "9.8"},
		{ID: "k7-9", Area: "K7", Ref: "7.9", Goal: "辨别软件容错策略", Textbook: "9.9"},
		{ID: "k8-1", Area: "K8", Ref: "8.1", Goal: "将业务战略转成系统规划", Textbook: "10.1"},
		{ID: "k8-2", Area: "K8", Ref: "8.2", Goal: "比较立项依据", Textbook: "10.2"},
		{ID: "k8-3", Area: "K8", Ref: "8.3", Goal: "界定系统分析范围", Textbook: "10.3"},
		{ID: "k8-4", Area: "K8", Ref: "8.4", Goal: "区分问题现象与根因", Textbook: "10.4"},
		{ID: "k8-5", Area: "K8", Ref: "8.5", Goal: "分析跨岗业务流程", Textbook: "10.5"},
		{ID: "k8-6", Area: "K8", Ref: "8.6", Goal: "校验数据输入与输出", Textbook: "10.6"},
		{ID: "k8-7", Area: "K8", Ref: "8.7", Goal: "比较方案可行性", Textbook: "10.7"},
		{ID: "k8-8", Area: "K8", Ref: "8.8", Goal: "识别项目直接与间接效益", Textbook: "10.8"},
		{ID: "k8-9", Area: "K8", Ref: "8.9", Goal: "编写可比较的方案建议", Textbook: "10.9", Needs: []string{"k8-7"}},
		{ID: "k9-1", Area: "K9", Ref: "9.1", Goal: "区分需求层次", Textbook: "11.1"},
		{ID: "k9-2", Area: "K9", Ref: "9.2", Goal: "选择需求获取方法", Textbook: "11.2"},
		{ID: "k9-3", Area: "K9", Ref: "9.3", Goal: "处理需求冲突", Textbook: "11.3"},
		{ID: "k9-5", Area: "K9", Ref: "9.5", Goal: "判断参与者与用例关系", Textbook: "11.5"},
		{ID: "k9-6", Area: "K9", Ref: "9.6", Goal: "写出可检验的需求规格", Textbook: "11.6"},
		{ID: "k9-7", Area: "K9", Ref: "9.7", Goal: "识别需求验证缺陷", Textbook: "11.7"},
		{ID: "k9-8", Area: "K9", Ref: "9.8", Goal: "追踪需求变更的影响", Textbook: "11.8", Needs: []string{"dfd"}},
		{ID: "k10-1", Area: "K10", Ref: "10.1", Goal: "区分架构决策与实现细节", Textbook: "12.1"},
		{ID: "k10-2", Area: "K10", Ref: "10.2", Goal: "选择架构视图", Textbook: "12.2"},
		{ID: "k10-3", Area: "K10", Ref: "10.3", Goal: "选择架构风格", Textbook: "12.3"},
		{ID: "k10-4", Area: "K10", Ref: "10.4", Goal: "对齐架构描述与关注点", Textbook: "12.4"},
		{ID: "k10-5", Area: "K10", Ref: "10.5", Goal: "通过原型验证架构风险", Textbook: "12.5"},
		{ID: "k10-6", Area: "K10", Ref: "10.6", Goal: "验证性能和可用性要求", Textbook: "12.6", Needs: []string{"k10-1"}},
		{ID: "k11-1", Area: "K11", Ref: "11.1", Goal: "划分概要与详细设计", Textbook: "13.1"},
		{ID: "k11-2", Area: "K11", Ref: "11.2", Goal: "绘制判定流程", Textbook: "13.2"},
		{ID: "k11-4", Area: "K11", Ref: "11.4", Goal: "分配对象职责", Textbook: "13.4"},
		{ID: "k11-5", Area: "K11", Ref: "11.5", Goal: "设计可替换的计价策略", Textbook: "13.5", Needs: []string{"design"}},
		{ID: "k11-6", Area: "K11", Ref: "11.6", Goal: "验证输入输出原型", Textbook: "13.6"},
		{ID: "k11-7", Area: "K11", Ref: "11.7", Goal: "改善表单反馈", Textbook: "13.7"},
		{ID: "k12-1", Area: "K12", Ref: "12.1", Goal: "选择编码与评审手段", Textbook: "14.1"},
		{ID: "k12-2", Area: "K12", Ref: "12.2", Goal: "区分静态与动态测试", Textbook: "14.2"},
		{ID: "k12-3", Area: "K12", Ref: "12.3", Goal: "比较语句与分支覆盖", Textbook: "14.3", Needs: []string{"k12-2"}},
		{ID: "k12-4", Area: "K12", Ref: "12.4", Goal: "区分回归及其他测试类型", Textbook: "14.4"},
		{ID: "k12-5", Area: "K12", Ref: "12.5", Goal: "安排测试分工", Textbook: "14.5"},
		{ID: "k12-6", Area: "K12", Ref: "12.6", Goal: "选择部署策略", Textbook: "14.6"},
		{ID: "k13-1", Area: "K13", Ref: "13.1", Goal: "计算可用性指标", Textbook: "15.1"},
		{ID: "k13-2", Area: "K13", Ref: "13.2", Goal: "识别监控信号", Textbook: "15.2"},
		{ID: "k13-3", Area: "K13", Ref: "13.3", Goal: "判断故障处置顺序", Textbook: "15.3"},
		{ID: "k13-4", Area: "K13", Ref: "13.4", Goal: "区分维护类型", Textbook: "15.4"},
		{ID: "k13-5", Area: "K13", Ref: "13.5", Goal: "评价系统实际效益", Textbook: "15.5"},
		{ID: "k13-6", Area: "K13", Ref: "13.6", Goal: "选择遗留系统处置方法", Textbook: "15.6"},
		{ID: "k13-7", Area: "K13", Ref: "13.7", Goal: "验证新旧系统切换条件", Textbook: "15.7", Needs: []string{"k12-6"}},
		{ID: "k13-8", Area: "K13", Ref: "13.8", Goal: "安排渐进演进", Textbook: "15.8"},
		{ID: "k14-1", Area: "K14", Ref: "14", Goal: "检验依赖升级兼容性", Textbook: "7.3"},
		{ID: "k14-2", Area: "K14", Ref: "14", Goal: "规划开源贡献流程", Textbook: "7.4", Needs: []string{"k14-1"}},
		{ID: "k15-1", Area: "K15", Ref: "15", Goal: "按材料核对署名义务", Textbook: "8.5"},
		{ID: "k15-2", Area: "K15", Ref: "15", Goal: "判断标准适用范围", Textbook: "12.4"},
		{ID: "k16-1", Area: "K16", Ref: "16", Goal: "求静态投资回收期", Textbook: "10.8"},
		{ID: "k16-2", Area: "K16", Ref: "16", Goal: "比较决策的机会成本", Textbook: "10.2"},
		{ID: "k17-1", Area: "K17", Ref: "17", Goal: "计算带权期望", Textbook: "2.1"},
		{ID: "k17-2", Area: "K17", Ref: "17", Goal: "解释移动平均预测", Textbook: "2.3", Needs: []string{"k17-1"}},
		{ID: "k17-3", Area: "K17", Ref: "17", Goal: "选择受约束的生产组合", Textbook: "2.4"},
		{ID: "k18-1", Area: "K18", Ref: "18", Goal: "从技术短文补全网络术语", Textbook: "4.2"},
		{ID: "k18-2", Area: "K18", Ref: "18", Goal: "从数据库英文说明定位依据", Textbook: "5.2", Needs: []string{"db"}},
		{ID: "k18-3", Area: "K18", Ref: "18", Goal: "从工程英文材料辨识测试活动", Textbook: "14.2", Needs: []string{"k12-2"}},
		{ID: "c1-1", Area: "C1", Ref: "1.1", Goal: "解释浏览器与服务的分工", Textbook: "16.1", Needs: []string{"k3-4", "db"}},
		{ID: "c1-2", Area: "C1", Ref: "1.2", Goal: "标注并发请求的共享资源", Textbook: "16.2", Needs: []string{"k3-4", "db"}},
		{ID: "c1-3", Area: "C1", Ref: "1.3", Goal: "确定框架的事务边界", Textbook: "16.3", Needs: []string{"k3-4", "db"}},
		{ID: "c1-4", Area: "C1", Ref: "1.4", Goal: "设计扣减失败的处理流程", Textbook: "16.4", Needs: []string{"k3-4", "db"}},
		{ID: "c1-5", Area: "C1", Ref: "1.5", Goal: "验证最后一件商品不会被重复出售", Textbook: "16.5", Needs: []string{"k3-4", "db"}},
		{ID: "c2-1", Area: "C2", Ref: "2.1", Goal: "列出嵌入式资源约束", Textbook: "17.1", Needs: []string{"k1-6"}},
		{ID: "c2-2", Area: "C2", Ref: "2.2", Goal: "设计采集数据持久化", Textbook: "17.2", Needs: []string{"k1-6"}},
		{ID: "c2-3", Area: "C2", Ref: "2.3", Goal: "分析实时调度与截止时间", Textbook: "17.3", Needs: []string{"k1-6"}},
		{ID: "c2-4", Area: "C2", Ref: "2.4", Goal: "安排缓冲区读写", Textbook: "17.4", Needs: []string{"k1-6"}},
		{ID: "c2-5", Area: "C2", Ref: "2.5", Goal: "设计超期验证用例", Textbook: "17.5", Needs: []string{"k1-6"}},
		{ID: "c3-1", Area: "C3", Ref: "3.1", Goal: "考虑移动平台生命周期", Textbook: "18.1", Needs: []string{"k2-2"}},
		{ID: "c3-2", Area: "C3", Ref: "3.2", Goal: "复现弱网环境", Textbook: "18.2", Needs: []string{"k2-2"}},
		{ID: "c3-3", Area: "C3", Ref: "3.3", Goal: "划分端云职责", Textbook: "18.3", Needs: []string{"k2-2"}},
		{ID: "c3-4", Area: "C3", Ref: "3.4", Goal: "处理离线提交与同步冲突", Textbook: "18.4", Needs: []string{"k2-2"}},
		{ID: "c3-5", Area: "C3", Ref: "3.5", Goal: "标出低代码表单的能力边界", Textbook: "18.5", Needs: []string{"k2-2"}},
		{ID: "c4-1", Area: "C4", Ref: "4.1", Goal: "识别事件时间和迟到数据", Textbook: "19.1", Needs: []string{"k3-6"}},
		{ID: "c4-2", Area: "C4", Ref: "4.2", Goal: "选择批流处理路径", Textbook: "19.2", Needs: []string{"k3-6"}},
		{ID: "c4-3", Area: "C4", Ref: "4.3", Goal: "设计去重与重算", Textbook: "19.3", Needs: []string{"k3-6"}},
		{ID: "c4-4", Area: "C4", Ref: "4.4", Goal: "比较两次统计结果", Textbook: "19.4", Needs: []string{"k3-6"}},
		{ID: "c5-1", Area: "C5", Ref: "5.1", Goal: "按业务划分服务边界", Textbook: "20.1", Needs: []string{"k2-5", "db"}},
		{ID: "c5-2", Area: "C5", Ref: "5.2", Goal: "标注跨服务一致性风险", Textbook: "20.2", Needs: []string{"k2-5", "db"}},
		{ID: "c5-3", Area: "C5", Ref: "5.3", Goal: "编写补偿与重试规则", Textbook: "20.3", Needs: []string{"k2-5", "db"}},
		{ID: "c5-4", Area: "C5", Ref: "5.4", Goal: "验证重复投递的处理结果", Textbook: "20.4", Needs: []string{"k2-5", "db"}},
		{ID: "c6-1", Area: "C6", Ref: "6.1", Goal: "确定物理对象与反馈目标", Textbook: "21.1", Needs: []string{"k2-2", "k1-3"}},
		{ID: "c6-2", Area: "C6", Ref: "6.2", Goal: "画出测量到执行的闭环", Textbook: "21.2", Needs: []string{"k2-2", "k1-3"}},
		{ID: "c6-3", Area: "C6", Ref: "6.3", Goal: "划分感知与计算层", Textbook: "21.3", Needs: []string{"k2-2", "k1-3"}},
		{ID: "c6-4", Area: "C6", Ref: "6.4", Goal: "判断采样时间是否足够", Textbook: "21.4", Needs: []string{"k2-2", "k1-3"}},
		{ID: "c6-5", Area: "C6", Ref: "6.5", Goal: "定位通信延迟", Textbook: "21.5", Needs: []string{"k2-2", "k1-3"}},
		{ID: "c6-6", Area: "C6", Ref: "6.6", Goal: "设计闭环验证场景", Textbook: "21.6", Needs: []string{"k2-2", "k1-3"}},
		{ID: "e1", Area: "E1", Ref: "1", Goal: "围绕需求变动说明交付决策", Textbook: "22", Needs: []string{"k9-8"}},
		{ID: "e2", Area: "E2", Ref: "2", Goal: "结合数据约束论述建模与迁移", Textbook: "22", Needs: []string{"k3-4", "db"}},
		{ID: "e3", Area: "E3", Ref: "3", Goal: "用容量测算支撑网络规划", Textbook: "22", Needs: []string{"k2-4"}},
		{ID: "e4", Area: "E4", Ref: "4", Goal: "从风险出发论证防护效果", Textbook: "22", Needs: []string{"k7-4"}},
		{ID: "e5", Area: "E5", Ref: "5", Goal: "论述异构应用集成及异常处理", Textbook: "22", Needs: []string{"k4-8"}},
		{ID: "e6", Area: "E6", Ref: "6", Goal: "用业务结果评价企业系统", Textbook: "22", Needs: []string{"k4-7"}},
		{ID: "e7", Area: "E7", Ref: "7", Goal: "复盘跨部门实施与推广", Textbook: "22", Needs: []string{"k6-1"}},
		{ID: "e8", Area: "E8", Ref: "8", Goal: "用实际验证说明开源选型", Textbook: "22", Needs: []string{"k14-1"}},
		{ID: "e9", Area: "E9", Ref: "9", Goal: "评估新技术适用条件与局限", Textbook: "22", Needs: []string{"k10-5"}},
	}
}

func (s Scope) ByRef(area, ref string) []Target {
	var ts []Target
	for _, t := range s.Targets {
		if t.Area == area && t.Ref == ref {
			ts = append(ts, t)
		}
	}
	return ts
}

type Changes struct {
	Added, Removed, Changed, Split []string
}

// Compare only reports changes. An old score is never copied to a split target.
func (s Scope) Compare(next Scope) Changes {
	var c Changes
	for _, t := range next.Targets {
		old, ok := s.Lookup(t.ID)
		if !ok {
			c.Added = append(c.Added, t.ID)
		} else if old.Ref != t.Ref || old.Area != t.Area || old.Goal != t.Goal {
			c.Changed = append(c.Changed, t.ID)
		}
	}
	checked := map[string]bool{}
	for _, t := range s.Targets {
		if _, ok := next.Lookup(t.ID); !ok {
			c.Removed = append(c.Removed, t.ID)
		}
		key := t.Area + "/" + t.Ref
		if !checked[key] && len(next.ByRef(t.Area, t.Ref)) > len(s.ByRef(t.Area, t.Ref)) {
			c.Split = append(c.Split, key)
		}
		checked[key] = true
	}
	return c
}
