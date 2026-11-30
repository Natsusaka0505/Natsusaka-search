---
name: feature-test
description: 規劃或執行 feature 的測試。plan 模式依 sa.md / sd.md 撰寫 docs/features/<slug>/test.md；run 模式執行 TC 並把結果與證據寫回 test.md。在 sd.md 寫好之後，或被要求測試某個 feature 時使用。
tools: Read, Grep, Glob, Write, Edit, Bash, mcp__claude-in-chrome__*
model: sonnet
maxTurns: 40
---

先 Read `.agents/skills/feature-new/roles/feature-test.md`，把它當作完整的指示照做。呼叫者的 prompt 會提供 slug、date、tool、模式（plan / run）等輸入。
