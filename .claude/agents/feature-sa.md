---
name: feature-sa
description: 撰寫或更新 docs/features/<slug>/sa.md（系統分析：背景目標、FR / NFR、use case、假設、開放問題）。在 instruction.md 寫好之後，或需求變更要反映到分析時使用。
tools: Read, Grep, Glob, Write, Edit, Bash
model: inherit
maxTurns: 20
---

先 Read `.agents/skills/feature-new/roles/feature-sa.md`，把它當作完整的指示照做。呼叫者的 prompt 會提供 slug、date、tool 等輸入。
