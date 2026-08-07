<script setup>
import { ref } from "vue";

import BaseButton from "../components/common/BaseButton.vue";
import BaseCard from "../components/common/BaseCard.vue";
import BaseIcon from "../components/common/BaseIcon.vue";

const editing = ref(false);

const report = ref({
  date: "2026-08-06",
  generatedAt: "18:10",
  status: "generated",
  summary:
    "今日主要完成工作空间创建流程优化、SQLite 初始化问题修复和 Git 分支切换检测逻辑补充。",
  completed: [
    "优化工作空间创建流程，补充模板选择与权限配置。",
    "修复 SQLite 初始化失败问题，增加重试与错误日志。",
    "补充分支切换检测逻辑，避免未提交变更误判。",
    "整理 SIP 登录流程文档并补充时序说明。",
  ],
  problems: [
    "Wails 前端绑定初始化顺序仍需补充自动化测试。",
    "大文件 Diff 提取性能需要继续评估。",
  ],
  next: [
    "接入真实文件扫描记录。",
    "完成阶段总结确认流程。",
    "补充日报导出 Markdown 功能。",
  ],
});

function saveReport() {
  editing.value = false;
  console.log("TODO: 调用 Wails API 保存日报", report.value);
}

function exportReport() {
  console.log("TODO: 调用 Wails API 导出日报");
}
</script>

<template>
  <main class="report-page">
    <header class="report-header">
      <div>
        <div class="title-row">
          <h1>{{ report.date }} 日报</h1>

          <span class="status-badge">
            <BaseIcon name="check" :size="13" />
            已生成
          </span>
        </div>

        <p>
          {{ report.generatedAt }} 生成 · MCS 后端开发
        </p>
      </div>

      <div class="header-actions">
        <BaseButton
          variant="secondary"
          icon="file"
          @click="exportReport"
        >
          导出 Markdown
        </BaseButton>

        <BaseButton
          v-if="!editing"
          icon="daily"
          @click="editing = true"
        >
          编辑日报
        </BaseButton>

        <BaseButton
          v-else
          icon="check"
          @click="saveReport"
        >
          保存修改
        </BaseButton>
      </div>
    </header>

    <div class="report-layout">
      <section class="report-content">
        <BaseCard padding="24px">
          <h2>今日概述</h2>

          <textarea
            v-if="editing"
            v-model="report.summary"
            class="summary-editor"
            rows="5"
          />

          <p v-else class="summary">
            {{ report.summary }}
          </p>
        </BaseCard>

        <BaseCard padding="24px">
          <h2>已完成工作</h2>

          <ol class="report-list ordered">
            <li v-for="item in report.completed" :key="item">
              {{ item }}
            </li>
          </ol>
        </BaseCard>

        <BaseCard padding="24px">
          <h2>问题与风险</h2>

          <ul class="report-list warning">
            <li v-for="item in report.problems" :key="item">
              {{ item }}
            </li>
          </ul>
        </BaseCard>

        <BaseCard padding="24px">
          <h2>明日计划</h2>

          <ul class="report-list plan">
            <li v-for="item in report.next" :key="item">
              {{ item }}
            </li>
          </ul>
        </BaseCard>
      </section>

      <aside class="report-sidebar">
        <BaseCard padding="20px">
          <h2>日报信息</h2>

          <dl class="meta-list">
            <div>
              <dt>工作空间</dt>
              <dd>MCS 后端开发</dd>
            </div>

            <div>
              <dt>阶段总结</dt>
              <dd>12 条</dd>
            </div>

            <div>
              <dt>代码提交</dt>
              <dd>18 次</dd>
            </div>

            <div>
              <dt>文件变更</dt>
              <dd>40 个</dd>
            </div>
          </dl>
        </BaseCard>

        <BaseCard padding="20px">
          <h2>重点标签</h2>

          <div class="tags">
            <span>后端开发</span>
            <span>缺陷修复</span>
            <span>文档</span>
            <span>优化</span>
          </div>
        </BaseCard>
      </aside>
    </div>
  </main>
</template>

<style scoped>
.report-page {
  min-height: 100vh;
  padding: 28px;
  background: var(--color-page);
}

.report-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  max-width: 1160px;
  margin: 0 auto 18px;
  gap: 20px;
}

.title-row {
  display: flex;
  align-items: center;
  gap: 10px;
}

.title-row h1 {
  margin: 0;
  font-size: 25px;
  letter-spacing: -0.03em;
}

.report-header p {
  margin: 7px 0 0;
  color: var(--color-text-muted);
  font-size: 12px;
}

.status-badge {
  display: inline-flex;
  align-items: center;
  padding: 5px 8px;
  gap: 4px;
  color: #039855;
  font-size: 10px;
  font-weight: 700;
  background: var(--color-success-soft);
  border-radius: var(--radius-round);
}

.header-actions {
  display: flex;
  gap: 10px;
}

.report-layout {
  display: grid;
  max-width: 1160px;
  grid-template-columns: minmax(0, 1fr) 280px;
  align-items: start;
  margin: 0 auto;
  gap: 14px;
}

.report-content,
.report-sidebar {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.report-content h2,
.report-sidebar h2 {
  margin: 0 0 14px;
  font-size: 15px;
}

.summary {
  margin: 0;
  color: var(--color-text-secondary);
  font-size: 13px;
  line-height: 1.9;
}

.summary-editor {
  width: 100%;
  padding: 12px;
  color: var(--color-text-primary);
  line-height: 1.8;
  background: #ffffff;
  border: 1px solid var(--color-border-strong);
  border-radius: var(--radius-sm);
  outline: none;
  resize: vertical;
}

.summary-editor:focus {
  border-color: var(--color-primary);
  box-shadow: 0 0 0 3px rgba(36, 107, 253, 0.1);
}

.report-list {
  padding: 0;
  margin: 0;
  list-style: none;
  counter-reset: report-item;
}

.report-list li {
  position: relative;
  padding: 10px 12px 10px 36px;
  color: var(--color-text-secondary);
  font-size: 12px;
  line-height: 1.6;
  background: var(--color-surface-subtle);
  border-radius: var(--radius-sm);
}

.report-list li + li {
  margin-top: 8px;
}

.report-list.ordered li {
  counter-increment: report-item;
}

.report-list.ordered li::before {
  position: absolute;
  top: 10px;
  left: 11px;
  display: grid;
  width: 18px;
  height: 18px;
  place-items: center;
  color: var(--color-primary);
  font-size: 9px;
  font-weight: 750;
  content: counter(report-item);
  background: var(--color-primary-soft);
  border-radius: 50%;
}

.report-list.warning li::before,
.report-list.plan li::before {
  position: absolute;
  top: 16px;
  left: 15px;
  width: 7px;
  height: 7px;
  content: "";
  border-radius: 50%;
}

.report-list.warning li::before {
  background: var(--color-warning);
}

.report-list.plan li::before {
  background: var(--color-success);
}

.meta-list {
  margin: 0;
}

.meta-list > div {
  display: flex;
  justify-content: space-between;
  gap: 14px;
  padding: 11px 0;
  font-size: 11px;
  border-bottom: 1px solid #edf0f4;
}

.meta-list > div:last-child {
  border-bottom: 0;
}

.meta-list dt {
  color: var(--color-text-tertiary);
}

.meta-list dd {
  margin: 0;
  color: var(--color-text-primary);
  font-weight: 700;
}

.tags {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.tags span {
  padding: 6px 9px;
  color: var(--color-primary);
  font-size: 10px;
  font-weight: 650;
  background: var(--color-primary-soft);
  border-radius: var(--radius-sm);
}

@media (max-width: 880px) {
  .report-layout {
    grid-template-columns: 1fr;
  }

  .report-header {
    align-items: flex-start;
    flex-direction: column;
  }
}
</style>
