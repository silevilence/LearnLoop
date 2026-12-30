# LearnLoop 学习产品调研

2026-12-30 · 两个指定项目与八个补充项目。按课程样例、源码、项目文档和公开考试资料核对，未安装运行第三方应用。另用本机 SQLite 内存库复现了 zx-study 错题表的两条写入语句。

**建议用同一个考点串起课堂、练习和复习。** 以网络最大流为例，两条支路最多各送来 4 和 3，共用出口从 6 扩到 9，最大流只能升到 7。有人错选 9，就带他回到原图检查两条支路。下次换一组容量再问，有助于区分“还记得答案”和“会找瓶颈”。

## Ohmwork 怎样把一个概念讲清楚

- **先有问题，再动手。** [课程目录](https://github.com/linjiejim/ohmwork/blob/e0c4e432713b6b37bc264dd6bccaef478af72651/src/curriculum/curriculum.ts#L17-L35)按阶段、章、节编排，每节标注难度、时长和关键词。[开发板案例](https://github.com/linjiejim/ohmwork/blob/e0c4e432713b6b37bc264dd6bccaef478af72651/src/content/boards/arduino-uno.mdx#L24-L44)先让人猜哪路供电，再带着读图、调参数，最后给出原理图出处。
- **动一次，图和数字一起变。** [欧姆定律课](https://github.com/linjiejim/ohmwork/blob/e0c4e432713b6b37bc264dd6bccaef478af72651/src/content/basics/ohms-law.mdx#L23-L63)把实验、例题和小测放在同一页。[实验代码](https://github.com/linjiejim/ohmwork/blob/e0c4e432713b6b37bc264dd6bccaef478af72651/src/widgets/basics/OhmsLawLab.tsx#L35-L82)根据电压和电阻算出电流，再同步更新电路、曲线上的点和读数，支持一键复位。
- **把提示写给具体的错误。** [练习组件](https://github.com/linjiejim/jim-learn/blob/be4bdf32f764da0bf3081c5157af35d0eaf35398/kit/src/lab/Quiz.tsx#L24-L40)只在组件内记选择，[答错时给对应提示，答对后解释原理](https://github.com/linjiejim/jim-learn/blob/be4bdf32f764da0bf3081c5157af35d0eaf35398/kit/src/lab/Quiz.tsx#L87-L92)。作者还会自动检查[每个干扰项都有提示](https://github.com/linjiejim/ohmwork/blob/e0c4e432713b6b37bc264dd6bccaef478af72651/src/tests/quizzes.test.ts#L47-L55)和[滑块两端的图形与算式](https://github.com/linjiejim/ohmwork/blob/e0c4e432713b6b37bc264dd6bccaef478af72651/src/tests/lessons.test.tsx#L60-L91)。
- **进度的含义有限。** 它使用的 [jim-learn v0.6.0](https://github.com/linjiejim/ohmwork/blob/e0c4e432713b6b37bc264dd6bccaef478af72651/package.json#L24)允许[手动标记学完](https://github.com/linjiejim/jim-learn/blob/be4bdf32f764da0bf3081c5157af35d0eaf35398/kit/src/site/LessonPage.tsx#L181-L191)，保存[课次与完成时间](https://github.com/linjiejim/jim-learn/blob/be4bdf32f764da0bf3081c5157af35d0eaf35398/kit/src/progress.ts#L4-L10)。LearnLoop 可以单独显示读到哪一课，另记独立答题的结果。

## zx-study 怎样组织练习和错题

- **分开练习和考试。** [日常练习](https://github.com/132465798a/zx-study/blob/50d9fc646da4289d3a92342d6d8c561d24e1761d/electron/db/repositories/practice.repo.ts#L307-L347)逐题判分并返回解析。[模拟考试](https://github.com/132465798a/zx-study/blob/50d9fc646da4289d3a92342d6d8c561d24e1761d/electron/db/repositories/exam.repo.ts#L220-L279)先保存答案，交卷再判。[简答题无关键词时](https://github.com/132465798a/zx-study/blob/50d9fc646da4289d3a92342d6d8c561d24e1761d/electron/db/scoring.ts#L123-L135)可以留给[练习结果页人工判断](https://github.com/132465798a/zx-study/blob/50d9fc646da4289d3a92342d6d8c561d24e1761d/src/views/practice/PracticeResultView.vue#L97-L117)。系统分析师的案例题可借此改成逐项核对评分点。
- **错题专练按最近错误选题。** 它[优先抽取最近答错且仍未掌握的题](https://github.com/132465798a/zx-study/blob/50d9fc646da4289d3a92342d6d8c561d24e1761d/electron/db/repositories/practice.repo.ts#L59-L85)，[不足时随机补题](https://github.com/132465798a/zx-study/blob/50d9fc646da4289d3a92342d6d8c561d24e1761d/electron/db/repositories/practice.repo.ts#L178-L197)。LearnLoop 的今日复习应按到期时间展示，额外练习单独提供。
- **避免把一次改对当成掌握。** [答题写入逻辑](https://github.com/132465798a/zx-study/blob/50d9fc646da4289d3a92342d6d8c561d24e1761d/electron/db/repositories/session.shared.ts#L239-L290)会覆盖同场同题的上次答案。按[错题表结构](https://github.com/132465798a/zx-study/blob/50d9fc646da4289d3a92342d6d8c561d24e1761d/electron/db/schema.ts#L275-L283)在空表复现，首次答对也写入一条“已掌握、错误 1 次”的记录，随后答错一次，表中的错误次数便增至 2。建议保留每次正式作答，只在实际答错时建错题，提示后改对仍安排独立复测。
- **每周题量只是一个指标。** [周目标](https://github.com/132465798a/zx-study/blob/50d9fc646da4289d3a92342d6d8c561d24e1761d/electron/db/repositories/goal.repo.ts#L21-L53)提供题量或正确率。备考还要能回答“哪些考点没有练过，哪些换个问法就不会”。

**素材边界。** [Ohmwork](https://github.com/linjiejim/ohmwork/blob/e0c4e432713b6b37bc264dd6bccaef478af72651/README.md#L70-L72) 与 [zx-study](https://github.com/132465798a/zx-study/blob/50d9fc646da4289d3a92342d6d8c561d24e1761d/README.md#L223-L227) 均标注 MIT，另分别说明厂商图纸与题库内容的权利归属。建议借鉴交互与流程，首批图、题和解析自行编写并记录来源。

## 另外八个项目，各取一个可验证的做法

下面按 LearnLoop 要解决的问题比较。源码链接锁定调研时的版本，在线手册与课程页可能更新。这里评估的是功能和设计取舍，未对不同产品做学习效果排名。

| 需要解决的问题 | 项目与一手证据 | 对 LearnLoop 的取舍 |
| --- | --- | --- |
| 怎样把抽象原理做成实验 | **Headroom** 的[利用率一课](https://github.com/linjiejim/headroom/blob/60d2d79cc0e60305a9a7750f1e0ca8267c383021/src/content/queueing/utilization.mdx#L12-L85)先提问，再放入可操作模型和测验。[预测组件](https://github.com/linjiejim/headroom/blob/60d2d79cc0e60305a9a7750f1e0ca8267c383021/src/lab/Guess.tsx#L28-L110)把猜测与揭晓分开。它和 Ohmwork [共用课程框架](https://github.com/linjiejim/jim-learn/blob/5bd79f70e80bd3f755fbe032064bb7ab18c024ce/docs/kit.md#L1-L16)，各自编写实验 | 统一课程外壳、交互事件和进度。每个实验只解释一个问题，允许先猜错。首次预测不计错题 |
| 最大流能否直接练 | **VisuAlgo** 的[网络流课](https://visualgo.net/en/maxflow)可在讲解与探索之间切换，[训练页](https://visualgo.net/training)可选网络流、难度、题量和时限 | 首课只保留一张图和一个可改参数。后续再增加逐步增广、残量网络及随机练习，避免第一屏堆满算法控件 |
| 动手操作怎么判对 | **Learn Git Branching** 区分[自由实验与关卡](https://github.com/pcottle/learnGitBranching/blob/cdbbede6251eb4ae309db78a0944ab2e050fda7b/README.md#L17-L32)，并[按关卡规则比较目标图与作答图](https://github.com/pcottle/learnGitBranching/blob/cdbbede6251eb4ae309db78a0944ab2e050fda7b/src/js/graph/treeCompare.js#L5-L64) | 若后续要求在图上分配流量，应接受所有满足容量、流量守恒且总量最优的方案，避免只认作者的一条操作路径 |
| 如何扩大题型 | **Khan Academy Perseus** 将[题目呈现与交互](https://github.com/Khan/perseus/blob/c2eb4e26fec5f4936d266d25a32660af49767521/README.md#L8-L13)和[分组件的校验与评分](https://github.com/Khan/perseus/blob/c2eb4e26fec5f4936d266d25a32660af49767521/packages/perseus-score/src/index.ts)组织起来 | 第一版仅支持单选。保留独立的题面、用户答案和判分规则，后续增加图操作或自评题时不重做复习功能 |
| 错题历史和待办怎么共存 | **DeepTutor** 的[练习说明](https://github.com/HKUDS/DeepTutor/blob/514d192bbfa519726a69214016abbd80fce349e9/docs-for-dev/PRACTICE.md)区分错题集合和到期队列，保留初答，支持暂停、重开。[接口测试](https://github.com/HKUDS/DeepTutor/blob/514d192bbfa519726a69214016abbd80fce349e9/tests/api/test_practice.py#L56-L160)覆盖重复请求、双标签页、未评分和日期边界 | 同一份记录生成不同视图，复习通过后仍可回看原错题。吸收重试测试，沿用 LearnLoop 的服务端自然日 |
| 怎样控制每天的复习量 | **Anki** 的[牌组选项](https://docs.ankiweb.net/manual/deck-options)区分每日限制、学习步骤与 FSRS 目标保留率，[筛选牌组](https://docs.ankiweb.net/manual/filtered-decks)支持额外复习 | 今日到期与主动加练分开。初版先把时间、是否独立、复习结果记准，暂缓引入需要校准的算法 |
| 软考题型如何组织 | **系统架构设计师练题台** 也[覆盖系统分析师的选择、案例与论文](https://github.com/AndyNull/ruankao-architect-practice/blob/94e40988ceb2f82274071a2d0583bf9fc3ddd089/README.md#L15-L23)。源码分别构造[未做、到期、最近答错队列](https://github.com/AndyNull/ruankao-architect-practice/blob/94e40988ceb2f82274071a2d0583bf9fc3ddd089/src/core.mjs#L48-L74)，按[历史计算复习状态](https://github.com/AndyNull/ruankao-architect-practice/blob/94e40988ceb2f82274071a2d0583bf9fc3ddd089/src/core.mjs#L155-L199) | 借鉴不同入口和“一段案例带多问”。把最近做对与隔天做对变式区分开，论文另用提纲与评分点 |
| 目录、资料和题目怎么连 | **软考星图** 的[项目说明](https://github.com/jycoast/ruankao/blob/3ea941524446028a7bb29b72278c507998e46cf9/README.md#L16-L34)列出题目筛选、错题复习、知识树、笔记和导图，并明确仓库不附题库 | 考点目录提供导航，实验解释原理。首批内容制作、审核和题源管理需要单独排期，安装一个刷题项目无法解决内容供应 |

### 哪些建议有依据，哪些仍是试验

- [美国教育科学研究院 WWC 学习指南](https://ies.ed.gov/ncee/wwc/PracticeGuide/1/Published)建议分散学习、穿插例题与练习、结合图和文字、用测验回忆要点。可据此设计“动手观察 → 独立做题 → 过几天换题”。具体间隔和通过次数是待验证的产品选择。
- [全国计算机专业技术资格考试办公室编写的大纲](https://www.tup.tsinghua.edu.cn/booksCenter/book_09190201.html)用于界定考试范围。[《系统分析师教程》第 2 版](https://www.tup.tsinghua.edu.cn/booksCenter/book_09190501.html)目录 §2.2 列出最小生成树、最短路径、网络与最大流量。下文方案选其中一小节，未推定考试频率、分值或下一次考试时间。
- [2026 年地方考试通知](https://gxt.xinjiang.gov.cn/gxt/tzgg/202608/a0d2251d1efa496ba604940711c78872.shtml)将系统分析师列在高级资格，科目为综合知识、案例分析、论文。用三种不同任务检验能力，先验证客观题，再用案例和写作检查迁移。
- [Headroom 的许可说明](https://github.com/linjiejim/headroom/blob/60d2d79cc0e60305a9a7750f1e0ca8267c383021/README.md#L54-L58)将源码与课文、习题、图像等分开。[练题台的说明](https://github.com/AndyNull/ruankao-architect-practice/blob/94e40988ceb2f82274071a2d0583bf9fc3ddd089/README.md#L114)也单列题库权属。调研只参考机制，不导入第三方课程、截图或整库试题。

**结论。** 先验证从一道错题能否准确回到实验里的某一步，并在另一天用不同题目证明自己真的学会了。详见[系统分析师试点与改造计划](../learning-plan.md)。
