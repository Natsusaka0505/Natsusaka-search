---
name: feature-task
description: 規劃或更新 docs/features/<slug>/task.md（任務清單與進度）。plan 模式把 sa / sd / test 拆成有順序的任務；update 模式依 git 紀錄與測試結果同步狀態、blockers 與日誌。在 test.md 寫好之後，或需要記錄 feature 進度時使用。
tools: Read, Grep, Glob, Write, Edit, Bash
model: sonnet
maxTurns: 15
---

先 Read `.agents/skills/feature-new/roles/feature-task.md`，把它當作完整的指示照做。呼叫者的 prompt 會提供 slug、date、owner、tool、模式（plan / update）等輸入。
