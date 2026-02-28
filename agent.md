## Architecture Philosophy

This codebase follows principles from John Ousterhout's *A Philosophy of Software Design*. The central goal is **complexity reduction**.

### 1. Prioritize Complexity Management

**Primary directive:** Reduce cognitive load for future developers.

- **Cognitive Load:** Minimize what a developer needs to know to complete a task
- **Change Amplification:** Reduce how many places must be modified for a single change

**When coding:**
- If a change requires modifications in multiple unrelated files, there is likely an **information leak**
- Consolidate related knowledge into a single module

### 2. Strategic Programming Over Tactical Programming

Do not prioritize speed of delivery over code quality.

- Allocate ~10-20% of effort to improving design
- Do not just "make it work"; make it **clean**
- Avoid being a "tactical tornado" who moves fast but leaves complexity behind

### 3. Build Deep Modules

Design modules that are **deep** rather than **shallow**.

- **Deep Modules:** Powerful functionality through a simple, narrow interface
  - Example: A file I/O module that hides complexity of buffering, error handling, and OS differences
- **Shallow Modules:** Complex interfaces for minimal internal logic (anti-pattern)

**Rule:** If a module's interface is nearly as complex as its implementation, it isn't providing enough abstraction.

### 4. Information Hiding vs. Information Leakage

The most important technique for achieving deep modules is **information hiding**.

- **Information Hiding:** Design modules so internal details are invisible to users
- **Information Leakage:** When a design decision is reflected in multiple modules (anti-pattern)

**When coding:**
- If changing one class requires changing another, identify and fix the leak
- Hide data structures, algorithms, and implementation details behind clean interfaces
- Do not expose internal complexity to callers

### 5. Define Errors Out of Existence

Exception handling is a major source of complexity.

**Prefer:** Define method behavior to eliminate the error condition
**Avoid:** Throwing exceptions for every edge case

**Example:**
- ❌ Bad: `delete_range()` throws an error if the range doesn't exist
- ✅ Good: Define `delete_range()` as "ensure this range does not exist" (if already gone, success)

### 6. Pull Complexity Downwards

When faced with where to handle complexity: push it into the module, not to callers.

**Rule:** Better for one module to be slightly more complex internally than for ten callers to handle that complexity.

**When coding:**
- Do not export complexity to callers
- Handle edge cases, defaults, and configuration internally when possible
- Make the common case trivially easy; hide the complex cases

### 7. Naming and Comments

#### Naming
- Names should be **intuitive** and **precise**
- If a name needs a comment to explain it, the name is poor
- Use consistent terminology across the codebase

#### Comments: Focus on the "Unknowns"

Comments document what is **not obvious** from the code.

**Do not:**
- Repeat the code (`i += 1  # Increment i` is useless)
- Describe mechanics obvious from reading the code

**Do:**
- Explain **intent** (the "why")
- Describe **results** and **side effects**
- Document **design decisions** and trade-offs
- Note **preconditions** and **constraints** (e.g., "input must be sorted", "not thread-safe")

#### Interface Comments

Write from the perspective of the **user** of the module.

- Describe high-level behavior, arguments, and return values
- Mention side effects and preconditions
- If a user must read implementation code to understand usage, the interface comment has failed

#### Document the "Why"

Code shows **what** the system does; comments should explain **why** it was built that way.

- Explain rationale behind non-obvious design choices
- Document trade-offs and algorithmic choices
- If using a workaround for a third-party bug, explain why so it isn't "cleaned up" later

#### Comment-First Development

Write comments **before** code as a design tool.

**Workflow:**
1. Write the interface comment for a method before implementing it
2. If the comment is difficult to write or feels wordy, the design is likely **shallow** or poorly structured
3. Use this as feedback to simplify the design before committing to implementation

#### Cross-Module Documentation

For design decisions affecting multiple files:
- Create central "design notes" documentation
- Document in the primary entry point
- Do not scatter fragments of the same explanation across multiple files

### 8. Comparison: Good vs. Bad Comments

| Feature | Bad Comment (Redundant) | Good Comment (Informative) |
|---------|-------------------------|---------------------------|
| **Focus** | Explains what the code does | Explains intent or constraints |
| **Clarity** | Uses same words as function name | Adds information not in signature |
| **Depth** | Shallow; describes the "how" | Deep; describes the "why" or "what if" |

## Core Data Models

The system uses **hybrid data models** that combine structured metadata with natural language content. This design provides type safety for programmatic operations while preserving the flexibility of LLM-based communication.

### Primary Models (defined in `models.py`)

#### `AgentTask`
Represents work to be done by an agent. Contains:
- `task_id`: Unique identifier
- `agent_type`: Which agent should handle this (enum-based for safety)
- `description`: Natural language task description
- `context`: Structured context from previous steps
- `max_results`: Constraint on result size

**Design rationale:** Simple interface hides task routing complexity. Agents receive clear instructions without needing to understand the full workflow.

#### `AgentResult`
Result returned after task execution. Contains:
- `status`: TaskStatus enum (PENDING, IN_PROGRESS, COMPLETED, FAILED)
- `content`: Natural language markdown result
- `sources`: List of Source objects with citations
- `metadata`: Extensible dict for agent-specific data
- `error`: Optional error message

**Design rationale:** Hybrid format allows orchestrator to route based on status while preserving rich natural language output for downstream consumption.

#### `Source`
Represents a citation (web page, financial report etc.):
- `title`, `url`, `authors`, `publication_date`
- `source_type`: "web","pdf", etc.
- `relevance_score`: Optional 0.0-1.0 relevance metric
- `to_citation(style)`: Generates formatted citations

**Design rationale:** Hides complexity of different source types behind unified interface. Citation formatting logic pulled into the model rather than scattered across callers.

#### `ResearchPlan`
Structured research plan created by Planner agent:
- `queries`: List of search queries to execute
- `focus_areas`: Key topics to emphasize
- `constraints`: Date ranges, source types, etc.
- `reasoning`: Chain-of-thought explanation

**Design rationale:** Separates "what to research" (Planner's job) from "how to execute" (Orchestrator's job). Single responsibility principle.

#### `EditorFeedback`
Quality assessment from Editor agent:
- `approved`: Boolean pass/fail decision
- `critique`: Detailed natural language feedback
- `missing_topics`: Gaps to address
- `refinement_suggestions`: Specific improvements
- `confidence`: 0.0-1.0 confidence score

**Design rationale:** Structured enough for orchestrator to make programmatic decisions (re-research if not approved), while preserving detailed feedback for improvement.

### Enums for Type Safety

- **`AgentType`**: PLANNER, FUNDAMENTAL_ANALYST, TECHNICAL_ANALYST, RISK_ANALYST, SUMMARIZER, EDITOR
  - Prevents routing errors from typos
- **`TaskStatus`**: PENDING, IN_PROGRESS, COMPLETED, FAILED
  - Deliberately omits "CANCELLED" - we define cancellation out of existence

## Agent Workflow

The system uses the **deepagents** framework with a coordinated multi-agent workflow:

### Main Orchestrator

The main agent receives user queries and coordinates the analysis workflow:
- Validates query is about stock analysis
- Extracts company name and ticker symbol
- Uses built-in `write_todos` to plan workflow steps
- Delegates to specialist subagents via `task()` tool
- Manages iteration based on editor feedback

### Workflow Steps

**1. Query Validation**
- Verify query is suitable for stock analysis
- Extract company name and ticker
- If invalid, politely explain and request stock-related query

**2. Parallel Research** (via task() delegation)
- **Fundamental Analyst Subagent**:
  - Tools: `get_stock_fundamentals`, `internet_search`
  - Analyzes valuation (P/E, PEG, Price/Book)
  - Assesses financial health (debt, profitability, cash flow)
  - Evaluates business quality and competitive position

- **Technical Analyst Subagent**:
  - Tools: `get_sec_filings`, `internet_search`
  - Reviews SEC filings (10-K, 10-Q) with HTML/PDF extraction
  - Analyzes price trends and technical indicators (RSI, MACD, MA, Bollinger Bands)
  - Identifies support/resistance levels and entry/exit signals

- **Risk Analyst Subagent**:
  - Tools: `internet_search`
  - Assesses market, sector, and company-specific risks
  - Evaluates credit, liquidity, and regulatory risks
  - Provides overall risk rating

**3. Synthesis**
- **Summarizer Subagent**:
  - Tools: None (works with provided analyses)
  - Integrates fundamental, technical, and risk perspectives
  - Produces comprehensive report with **BUY/HOLD/SELL** recommendation
  - Includes bull case, bear case, and clear rationale

**4. Quality Review**
- **Editor Subagent**:
  - Tools: None (reviews provided report)
  - Evaluates completeness, accuracy, coherence, actionability, balance
  - Provides quality ratings (1-5 scale)
  - Approves or requests refinement with specific feedback

**5. Iteration** (if needed)
- If editor requests refinement, orchestrator delegates back to summarizer
- Maximum 2 iterations to avoid excessive processing
- Editor feedback guides improvements

**6. Delivery**
- Final approved report presented to user
- Clear recommendation with supporting analysis
- All sources cited

### Deepagents Features in Action

- **Context Isolation**: Each subagent operates independently; main agent only sees final results
- **Parallel Execution**: Fundamental, Technical, and Risk analysts can run concurrently
- **File System**: Large SEC filings stored in filesystem, not context
- **Planning**: Main agent uses `write_todos` to track workflow steps
- **Clean Delegation**: Simple `task(name="subagent-name", task="description")` calls

**Design principle**: Orchestrator coordinates via delegation, subagents are specialists with narrow focus, deepagents framework handles complexity of context management and parallel execution.

### Rate Limit Management

The system uses strategic model selection to stay within Anthropic API rate limits:

**Problem**: With 3-5 subagents running in parallel, each making multiple API calls, the system can quickly exhaust rate limits:
- Sonnet 4/4.5: 50 requests/min, **30K input tokens/min**, **8K output tokens/min**
- Haiku 4: 50 requests/min, **50K input tokens/min**, **10K output tokens/min**

**Solution**: Hybrid model approach
1. **Main Orchestrator**: Uses Sonnet 4.5
   - Better reasoning for coordination and delegation
   - Makes fewer total calls (just coordination logic)
   - Worth the higher token cost

2. **Subagents**: Use Haiku 4
   - 67% more input token capacity (50K vs 30K)
   - 25% more output token capacity (10K vs 8K)
   - Faster execution (lower latency)
   - 5x cheaper than Sonnet
   - Sufficient for well-defined tasks (fundamental analysis, technical analysis, etc.)

3. **Token Budget Optimization**:
   - Main orchestrator: 8192 max_tokens (comprehensive reports + extensive source lists)
   - Subagents: 2048 max_tokens (matches ~800-1200 word outputs)
   - Prevents wasteful token allocation while ensuring complete deliverables

**Result**: System can run 3 subagents in parallel without hitting rate limits, while maintaining high-quality orchestration.

## System Evaluation

The project includes a comprehensive **LLM-as-judge evaluation framework** in `examples/evaluate_system.py` to assess system quality.

### Running Evaluations

```bash
# Run full system evaluation
uv run python examples/evaluate_system.py

# Results are generated in:
# - evaluation_report.md      # Human-readable detailed report
# - evaluation_data.json       # Machine-readable raw data
# - EVALUATION_SUMMARY.md      # Comprehensive analysis
# - EVALUATION_QUICKSTART.md   # Quick reference and action items
```

### Evaluation Metrics

**Quantitative Metrics:**
- **Execution time** - End-to-end analysis time per query
- **Source count** - Number of sources retrieved
- **Authoritative source %** - Percentage from trusted financial domains (Yahoo Finance, Wall Street Journal, Google Finance, Bloomberg, Reuters, SEC.gov, MarketWatch, Seeking Alpha)
- **Financial report recency** - Percentage of SEC filings (10Q, 10K, 8K) from last 2 years
- **Deduplication rate** - How effectively duplicate sources are consolidated
- **Price data accuracy** - Verification of stock price and fundamental metrics against market data

**Qualitative Metrics (LLM-as-Judge):**
- **Synthesis quality** (1-5 scale across 5 dimensions):
  - Accuracy: Correctness of information
  - Completeness: Coverage of key topics
  - Coherence: Logical flow and organization
  - Relevance: Alignment with query intent
  - Source usage: Citation quality and integration

**Quality Thresholds:**
- Synthesis quality: ≥4.0 average, no dimension <3.5
- Authoritative financial sources: ≥60%
- Financial report recency: ≥50% from last 2 years
- Must include at least one SEC filing when analyzing US public companies

### Why Evaluation-First?

This aligns with **strategic programming**:
- Objective quality assessment prevents tactical "ship it and see" mentality
- Automated evaluation enables confident refactoring
- Metrics guide architectural decisions with data rather than intuition
- LLM-as-judge provides sophisticated assessment of subjective quality

**Design note:** Evaluation is a first-class concern, not an afterthought. The system includes evaluation tooling from the start to ensure quality gates are enforced throughout development.

## Code Quality Standards

- **Line length:** 100 characters (configured in Ruff)
- **Type hints:** Required (enforced by mypy strict mode)
- **Testing:** All new modules require corresponding tests
- **Async:** Use `async`/`await` for I/O operations with the Anthropic API

## Design Principles Summary

> **Core Directive:** "Minimize the amount of information a developer must have in their head at any given time to understand the system."

When writing code in this repository:
1. Hide complexity, don't export it
2. Build deep modules with simple interfaces
3. Eliminate errors through design, not exception handling
4. Write comments that explain "why", not "what"
5. Use comment-first development for better module design
6. Consolidate knowledge; avoid information leakage
7. Strategic programming: invest in design quality
