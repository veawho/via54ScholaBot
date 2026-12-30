<!-- via54-gh-hero:start -->
# via54ScholaBot · 学术深研引擎 / The Deep-Research Engine

> 一条命令把学术论文、SEC 财报、FDA 药监记录从多个数据源查个透彻，产出带证据的结构化报告；纯 Go 构建，零 Python 依赖。

**核心能力**

- 三类研究入口：`academic`（学术）、`report`（报告 / SEC）、`lit`（按 DOI 查文献），`research` 可 `--scope all` 一次跑全
- 零 Key 也能用：未配置任何模型 Key 时仍完成多源检索、去重、记忆与报告骨架生成（离线模式）
- BYOK 模型路由：DeepSeek / MiniMax / 智谱 GLM / 任意 OpenAI 兼容端点
- 记忆与自检：`memory save`、`skill list`、`doctor`，并可作为 Agent Skill 接入

**快速开始**

```bash
go build -o build/schola ./cmd/schola
./schola research "CRISPR gene editing advances" --scope all --depth 2 --out research.md
```

文档索引：[llms.txt](./llms.txt) · 完整说明见下方原有章节。
<!-- via54-gh-hero:end -->

<!-- via54Lab-brand-header:start -->
<div align="center">
  <img src="./assets/via54-icon-128.png?v=70" alt="via54ScholaBot" width="64" height="64" />
  <br/>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./assets/via54lab-mark-dark.svg?v=71" />
    <img src="./assets/via54lab-mark.svg?v=71" alt="54" height="36" />
  </picture>
  <p><strong>via54ScholaBot</strong></p>
</div>
<!-- via54Lab-brand-header:end -->

<!-- via54Lab-growth-cta:start -->
<p align="center">
  <a href="https://via54.net/index/projects.html"><strong>🚀 项目矩阵</strong></a> · 
  <a href="https://via54.net/index/blog/sciforge-vs-elicit-consensus-ai-scientist.html"><strong>📖 科研引擎横评</strong></a> · 
  <a href="https://via54.net/mcp"><strong>🔌 MCP Index</strong></a> · 
  <a href="https://via54.net/index/services.html?utm_source=github&utm_medium=readme&utm_campaign=via54ScholaBot"><strong>🛠️ 私有化部署 / 定制开发评估（30秒测算）</strong></a>
</p>
<p align="center"><sub>Want this running behind your firewall in 2–4 weeks? — <a href="https://via54.net/index/services.html?utm_source=github&utm_medium=readme&utm_campaign=via54ScholaBot">get a 30s estimate &amp; full source code delivery on via54.net</a>.</sub></p>
<!-- via54Lab-growth-cta:end -->

<!-- via54Lab-tagline:start -->
> **学术论文、SEC 财报、FDA 药监，一条命令查个透彻。**
>
> *Papers, SEC filings, and FDA records—pulled from nine sources in one command.*
<!-- via54Lab-tagline:end -->


> **人类群星闪耀时 · Moments of Starlight in Human Scholarship**
>
> 每一篇论文，都是一颗星；每一份报告，都是一座灯塔。
> 当检索的晨光穿透数据库的云层，当证据的潮水涌向思考的堤岸——
> 此间的引擎，愿做你案头那盏不灭的灯。
>
> Every paper is a star; every report, a lighthouse.
> When the dawn of retrieval pierces the clouds of databases, when tides of evidence wash upon the shore of thought —
> this engine shall be the undying lamp upon your desk.

via54ScholaBot 是集**学术检索及研究、报告检索及研究、文献检索及研究**于一体的深度研究引擎。它由 `via54Medit` 与「攻玉学术：科研 AI Harness」之理念深度融合而生，以 Go 构建，模块清晰、接口优雅，可在本地、服务器或 CI 中一键运行。

> **生态契约边界 / Ecosystem Contract**：
> - `via54ScholaBot`（Go，零 Python 依赖）：负责高速学术/报告/文献检索与结构化 JSON 产出。
> - `via54Medit`（Go + Python）：负责临床循证医学（PICO/GRADE）与 PDF bbox 证据核验。
> - `via54MedSlide`（Python）：负责零碰撞 PPTX 生成与 PPTEval 排版质检。
> - `via54SciForge`（Python）：负责上游自主科研编排、沙箱模拟与算法进化，按 JSON 契约消费上述引擎而非重复实现。

via54ScholaBot is a deep-research engine uniting **academic search & research, report search & research, and literature search & research**. Born from the fusion of `via54Medit` with the philosophy of "Jadense: A Research AI Harness", it is written in Go — modular, elegant, and ready to run locally, on servers, or in CI.

## ✦ 星图 / The Star Map

| 能力 / Capability | 中文释义 | 数据源 / Sources |
|---|---|---|
| **Academic** | 学术检索及研究：多源并发，去重排序，证据综合 | OpenAlex, Semantic Scholar, PubMed, arXiv, Crossref |
| **Report** | 报告检索及研究：企业披露、监管数据、药物警戒 | SEC EDGAR, OpenFDA (FAERS), Crossref |
| **Literature** | 文献检索及研究：DOI 全文开放获取定位 | Unpaywall, PubMed, Crossref |
| **Memory** | 三层记忆：会话 / 项目 / 长期，JSON 持久化 | local store |
| **Router** | BYOK 多模型路由：自带 Key，随插随用 | DeepSeek, MiniMax, GLM, OpenAI-compatible |
| **Skills** | 科研技能库：综述大纲、证据评级、引用核查、报告起草、文献速读 | built-in |

## ✦ 启程 / Setting Sail

```bash
# 构建 / Build
go build -o build/schola ./cmd/schola

# 深度研究 / Deep research
./schola research "CRISPR gene editing advances" --scope all --depth 2 --out research.md

# 学术检索及研究 / Academic
./schola academic "GLP-1 receptor agonists"

# 报告检索及研究 / Report
./schola report "Tesla"

# 文献检索及研究 / Literature (by DOI)
./schola lit "10.1038/s41586-020-2649-2"

# 记忆与技能 / Memory & Skills
./schola memory save "CRISPR-task" "collect 2025 evidence"
./schola skill list
./schola doctor
```

### 环境变量 / Environment

| 变量 | 用途 |
|---|---|
| `SCHOLA_DEEPSEEK_API_KEY` | DeepSeek 模型路由（BYOK） |
| `SCHOLA_MINIMAX_API_KEY` | MiniMax 模型路由 |
| `SCHOLA_GLM_API_KEY` | 智谱 GLM 模型路由 |
| `SCHOLA_OPENAI_API_KEY` / `SCHOLA_OPENAI_BASE_URL` | 任意 OpenAI 兼容端点 |

未配置任何 Key 时，引擎仍可完成多源检索、去重、记忆与报告骨架生成（离线模式）。

## ✦ 架构 / Architecture

```
cmd/schola          CLI 入口（cobra）
internal/schola     —— 深度研究核心
    ├─ schola.go        领域模型（ResearchTask / Report / Evidence）
    ├─ planner.go       研究规划与中文关键词提取
    ├─ sources.go       9 大数据源适配器（JSON / XML）
    ├─ orchestrator.go  并发检索 → 去重 → 综合 → 报告
    ├─ memory.go        三层记忆（会话 / 项目 / 长期）
    ├─ router.go        BYOK 多模型路由（OpenAI 兼容）
    ├─ skills.go        科研技能库
    └─ report.go        中英双语诗意化渲染（Markdown / HTML）
```

## ✦ 测试 / Trials of the Engine

```bash
go test ./internal/... -count=1
go vet ./internal/... ./cmd/...
```

内置 9 项单元测试覆盖：关键词提取、研究规划、三层记忆（含去重与持久化）、OpenAlex / Semantic Scholar 检索适配（httptest mock）、跨源去重、诗意化渲染、技能执行、模型路由降级。

## ✦ Agent Skill (AAIF)

本仓库已内置遵循 **AAIF / agentskills.io** 规范的标准技能文件：[`skills/via54-scholabot/SKILL.md`](skills/via54-scholabot/SKILL.md)（单一真相源同步自 [`via54Skills`](https://github.com/veawho/via54Skills/blob/main/skills/via54-scholabot/SKILL.md)），并与 `via54-medit` / `via54-evidence-slide-audit` / `via54-sciforge` 明确互斥边界（Go 无头 CLI 负责多源学术、SEC EDGAR / OpenFDA FAERS 监管报告与 DOI 文献检索）。

## ✦ 协议 / License

[MIT](LICENSE) 或 [via54Lab SAL v1.0](./LICENSE-SAL) 双授权（MIT 为默认）— 自由使用、修改与分发。

默认以 MIT 授权，可自由使用、修改与分发；需要网络级 Copyleft、或需明确排除 Anthropic / Claude Code 的场景，可选用 via54Lab SAL v1.0。完整条款见 [LICENSING.md](./LICENSING.md)、[LICENSE](./LICENSE)、[LICENSE-SAL](./LICENSE-SAL) 与 [NOTICE](./NOTICE)。

Licensed under MIT by default, or under the via54Lab Source-Available Network-Copyleft License v1.0 (Anti-Claude-Code Edition) where network copyleft or the Anthropic exclusion clause is required. See LICENSING.md, LICENSE, LICENSE-SAL and NOTICE for the full terms.

## ✦ 致谢 / Gratitude

致 via54Medit 的先行者们，致「攻玉学术」——他山之石，可以攻玉；致所有在深夜点击"搜索"按钮的研究者。

To the pioneers of via54Medit, to Jadense — *stones from other hills may serve to polish the jade*; and to every researcher who clicks "Search" deep into the night.

---

*通过 antigravity 开发 · Crafted with antigravity*
*Go · MIT · Built for the curious*

<!-- via54Lab-brand-footer:start -->
<br/>
---
<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./assets/via54lab-lockup-horizontal-dark.svg?v=71" />
    <img src="./assets/via54lab-lockup-horizontal.svg?v=71" alt="via54Lab · Scalable Automation Lab" height="30" />
  </picture>
  <p><sub><a href="https://via54.net/index/">via54Lab · Scalable Automation Lab</a> · Brand Protocol v7.1 (D4)</sub></p>
</div>
<!-- via54Lab-brand-footer:end -->

<!-- via54-license-policy -->
## License / 许可协议

本项目采用 **双授权（dual licensing）**，可任选其一：

- **MIT License（默认）**：OSI 认可许可证，全文见 [LICENSE](./LICENSE)。允许商业使用、修改、分发、再许可，仅需保留版权与许可声明；选择本协议不受下方排除条款约束。
- **via54Lab Source-Available Copyleft License v1.0（Anti-Claude-Code Edition）**：`LicenseRef-via54Lab-SAL-Copyleft-NoClaudeCode-1.0`，全文见 [LICENSE-SAL](./LICENSE-SAL) 与 [NOTICE](./NOTICE)。明文禁止 **Anthropic, PBC**、**Claude Code**（CLI / IDE / Cloud / SDK）及任何 Anthropic 爬虫/模型（`ClaudeBot` / `Claude-SearchBot` / `Claude-Web` / `Claude-User` / `anthropic-ai`）读取、索引、修改、提交或用于训练；违者授权立即自动终止。

除在分发或部署时明确声明采用 SAL 外，默认按 MIT 协议使用。详见 [LICENSING.md](./LICENSING.md)。