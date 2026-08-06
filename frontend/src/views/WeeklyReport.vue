<script setup>
import BaseButton from "../components/common/BaseButton.vue";
import BaseCard from "../components/common/BaseCard.vue";
import BaseIcon from "../components/common/BaseIcon.vue";

const highlights = [
  {
    title: "工作空间模块",
    description: "完成 Workspace 领域对象、Service、Repository 与 Wails API 的首轮串联。",
    progress: 92,
  },
  {
    title: "文件监控设计",
    description: "明确扫描、Diff、阶段总结和分支切换检测的处理流程。",
    progress: 68,
  },
  {
    title: "协议与日志分析",
    description: "整理 SIP 登录、单呼和组呼过程中的关键接口与时序。",
    progress: 76,
  },
];

const dailyReports = [
  { date: "周一 · 08/03", count: 6, status: "已生成" },
  { date: "周二 · 08/04", count: 8, status: "已生成" },
  { date: "周三 · 08/05", count: 11, status: "已生成" },
  { date: "周四 · 08/06", count: 12, status: "已生成" },
  { date: "周五 · 08/07", count: 0, status: "待生成" },
];

function regenerateWeeklyReport() {
  console.log("TODO: 调用 Wails API 重新生成周报");
}
</script>

<template>
  <main class="weekly-page">
    <header class="weekly-header">
      <div>
        <div class="title-row">
          <h1>2026 年第 32 周周报</h1>

          <span class="status-badge">
            <BaseIcon name="check" :size="13" />
            草稿已生成
          </span>
        </div>

        <p>2026-08-03 至 2026-08-09 · MCS 后端开发</p>
      </div>

      <BaseButton
        icon="sparkles"
        @click="regenerateWeeklyReport"
      >
        重新生成周报
      </BaseButton>
    </header>

    <div class="summary-grid">
      <BaseCard padding="20px">
        <span>有效工作项</span>
        <strong>37</strong>
        <small>较上周 +9</small>
      </BaseCard>

      <BaseCard padding="20px">
        <span>代码提交</span>
        <strong>42</strong>
        <small>涉及 86 个文件</small>
      </BaseCard>

      <BaseCard padding="20px">
        <span>问题修复</span>
        <strong>11</strong>
        <small>高优先级 3 项</small>
      </BaseCard>

      <BaseCard padding="20px">
        <span>文档更新</span>
        <strong>8</strong>
        <small>SIP、接口与新人文档</small>
      </BaseCard>
    </div>

    <div class="weekly-layout">
      <section class="weekly-main">
        <BaseCard padding="24px">
          <h2>本周工作概述</h2>

          <p class="weekly-summary">
            本周重点完成 PulseBrief 工作空间模块首轮实现，梳理文件监听、
            Git 分支变化和 AI 阶段总结流程；同时继续分析 MCS 登录、
            SIP 呼叫与部署环境问题，为后续联调和功能开发补充资料。
          </p>
        </BaseCard>

        <BaseCard padding="24px">
          <h2>重点进展</h2>

          <div class="highlight-list">
            <article
              v-for="item in highlights"
              :key="item.title"
              class="highlight-item"
            >
              <div class="highlight-header">
                <div>
                  <h3>{{ item.title }}</h3>
                  <p>{{ item.description }}</p>
                </div>

                <strong>{{ item.progress }}%</strong>
              </div>

              <div class="progress-track">
                <span :style="{ width: `${item.progress}%` }" />
              </div>
            </article>
          </div>
        </BaseCard>

        <BaseCard padding="24px">
          <h2>下周计划</h2>

          <ul class="plan-list">
            <li>完成文件扫描 RuntimeManager 的首个可运行版本。</li>
            <li>设计并实现文件快照、Diff 与阶段总结数据表。</li>
            <li>将仪表盘 Mock 数据替换为 Wails API 返回数据。</li>
            <li>继续补充单呼失败日志的排查与验证记录。</li>
          </ul>
        </BaseCard>
      </section>

      <aside class="weekly-sidebar">
        <BaseCard padding="20px">
          <h2>每日日报</h2>

          <div class="daily-list">
            <div
              v-for="item in dailyReports"
              :key="item.date"
              class="daily-item"
            >
              <div>
                <strong>{{ item.date }}</strong>
                <span>{{ item.count }} 条工作总结</span>
              </div>

              <span
                class="daily-status"
                :class="{ pending: item.status === '待生成' }"
              >
                {{ item.status }}
              </span>
            </div>
          </div>
        </BaseCard>

        <BaseCard padding="20px">
          <h2>本周关键词</h2>

          <div class="keyword-list">
            <span>Wails</span>
            <span>SQLite</span>
            <span>Workspace</span>
            <span>SIP</span>
            <span>Git Diff</span>
            <span>Kubernetes</span>
          </div>
        </BaseCard>
      </aside>
    </div>
  </main>
</template>

<style scoped>
.weekly-page {
  min-height: 100vh;
  padding: 28px;
  background: var(--color-page);
}

.weekly-header {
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

.weekly-header p {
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

.summary-grid {
  display: grid;
  max-width: 1160px;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  margin: 0 auto 14px;
  gap: 12px;
}

.summary-grid :deep(.base-card) {
  display: flex;
  flex-direction: column;
}

.summary-grid span {
  color: var(--color-text-tertiary);
  font-size: 11px;
}

.summary-grid strong {
  margin-top: 9px;
  font-size: 27px;
}

.summary-grid small {
  margin-top: 7px;
  color: var(--color-text-muted);
  font-size: 10px;
}

.weekly-layout {
  display: grid;
  max-width: 1160px;
  grid-template-columns: minmax(0, 1fr) 300px;
  align-items: start;
  margin: 0 auto;
  gap: 14px;
}

.weekly-main,
.weekly-sidebar {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.weekly-main h2,
.weekly-sidebar h2 {
  margin: 0 0 15px;
  font-size: 15px;
}

.weekly-summary {
  margin: 0;
  color: var(--color-text-secondary);
  font-size: 13px;
  line-height: 1.9;
}

.highlight-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.highlight-item {
  padding: 14px;
  background: var(--color-surface-subtle);
  border: 1px solid #edf0f4;
  border-radius: var(--radius-md);
}

.highlight-header {
  display: flex;
  justify-content: space-between;
  gap: 18px;
}

.highlight-header h3 {
  margin: 0;
  font-size: 12px;
}

.highlight-header p {
  margin: 6px 0 0;
  color: var(--color-text-tertiary);
  font-size: 10.5px;
  line-height: 1.6;
}

.highlight-header > strong {
  color: var(--color-primary);
  font-size: 12px;
}

.progress-track {
  height: 5px;
  margin-top: 12px;
  overflow: hidden;
  background: #e8edf4;
  border-radius: var(--radius-round);
}

.progress-track span {
  display: block;
  height: 100%;
  background: linear-gradient(90deg, var(--color-primary), #76a4ff);
  border-radius: inherit;
}

.plan-list {
  padding-left: 20px;
  margin: 0;
  color: var(--color-text-secondary);
  font-size: 12px;
  line-height: 2;
}

.daily-list {
  display: flex;
  flex-direction: column;
}

.daily-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 11px 0;
  gap: 12px;
  border-bottom: 1px solid #edf0f4;
}

.daily-item:last-child {
  border-bottom: 0;
}

.daily-item > div {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.daily-item strong {
  font-size: 10.5px;
}

.daily-item span {
  color: var(--color-text-muted);
  font-size: 9.5px;
}

.daily-status {
  padding: 5px 7px;
  color: #039855 !important;
  font-weight: 700;
  background: var(--color-success-soft);
  border-radius: var(--radius-round);
}

.daily-status.pending {
  color: #b54708 !important;
  background: var(--color-warning-soft);
}

.keyword-list {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.keyword-list span {
  padding: 6px 9px;
  color: var(--color-primary);
  font-size: 10px;
  font-weight: 650;
  background: var(--color-primary-soft);
  border-radius: var(--radius-sm);
}

@media (max-width: 900px) {
  .summary-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .weekly-layout {
    grid-template-columns: 1fr;
  }
}
</style>
