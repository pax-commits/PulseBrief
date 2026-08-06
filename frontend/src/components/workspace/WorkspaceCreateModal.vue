<script setup>
import { computed, reactive, ref, watch } from "vue";

import { Create } from "../../../wailsjs/go/wailsapi/WorkspaceAPI";

import BaseButton from "../common/BaseButton.vue";
import BaseIcon from "../common/BaseIcon.vue";

const props = defineProps({
  open: {
    type: Boolean,
    default: false,
  },
});

const emit = defineEmits(["close", "created"]);

const submitting = ref(false);
const errorMessage = ref("");
const showAdvanced = ref(false);

const defaultForm = () => ({
  name: "",
  description: "",

  watchPath: "",
  fileExtensions: ".go,.md,.vue,.js,.ts,.json",
  excludePatterns: ".git,node_modules,vendor,dist",
  scanIntervalMinutes: 5,
  changeDetection: "content_hash",
  followSymlinks: false,
  maxFileSizeMB: 10,
  gitEnabled: false,

  workScheduleEnabled: false,
  timezone: "Asia/Shanghai",
  workdays: [1, 2, 3, 4, 5],
  startTime: "09:00",
  endTime: "18:00",
  pauseOutsideWorkTime: false,

  generateSegmentSummary: true,
  minChangeIntervalMinutes: 10,

  dailyReportEnabled: false,
  dailyGenerateMode: "manual",
  dailyGenerateTime: "18:00",

  weeklyReportEnabled: false,
  weeklyGenerateMode: "manual",
  weeklyGenerateWeekday: 5,
  weeklyGenerateTime: "18:00",
  weekStart: 1,

  outputDirectory: "",
  retentionDays: 0,

  aiConfigId: "default",
  aiProvider: "openai",
  aiModel: "gpt-4.1-mini",
  temperature: 0.7,
  maxTokens: 4096,
});

const form = reactive(defaultForm());

const weekdayOptions = [
  { label: "周一", value: 1 },
  { label: "周二", value: 2 },
  { label: "周三", value: 3 },
  { label: "周四", value: 4 },
  { label: "周五", value: 5 },
  { label: "周六", value: 6 },
  { label: "周日", value: 0 },
];

const submitText = computed(() => {
  return submitting.value ? "正在创建..." : "创建工作空间";
});

watch(
  () => props.open,
  (open) => {
    if (open) {
      errorMessage.value = "";
    }
  },
);

function minutesToDuration(minutes) {
  return Number(minutes) * 60 * 1_000_000_000;
}

function splitValues(value) {
  return String(value)
    .split(",")
    .map((item) => item.trim())
    .filter(Boolean);
}

function resetForm() {
  Object.assign(form, defaultForm());
  errorMessage.value = "";
  showAdvanced.value = false;
}

function closeModal() {
  if (submitting.value) {
    return;
  }

  emit("close");
}

function handleOverlayClick(event) {
  if (event.target === event.currentTarget) {
    closeModal();
  }
}

function validateForm() {
  if (!form.name.trim()) {
    return "请输入工作空间名称";
  }

  if (!form.watchPath.trim()) {
    return "请输入需要监听的文件或目录";
  }

  if (Number(form.scanIntervalMinutes) <= 0) {
    return "扫描间隔必须大于 0";
  }

  if (Number(form.maxFileSizeMB) <= 0) {
    return "最大文件大小必须大于 0";
  }

  if (form.changeDetection === "git_diff" && !form.gitEnabled) {
    return "使用 Git Diff 检测时必须启用 Git 感知";
  }

  if (form.workScheduleEnabled && form.workdays.length === 0) {
    return "请至少选择一个工作日";
  }

  if (
    (form.dailyReportEnabled || form.weeklyReportEnabled) &&
    !form.outputDirectory.trim()
  ) {
    return "启用日报或周报后必须填写报告输出目录";
  }

  if (!form.aiConfigId.trim()) {
    return "请输入 AI 配置 ID";
  }

  if (!form.aiProvider.trim()) {
    return "请输入 AI 服务提供商";
  }

  if (!form.aiModel.trim()) {
    return "请输入 AI 模型";
  }

  return "";
}

function buildRequest() {
  return {
    name: form.name.trim(),
    description: form.description.trim(),

    watchConfig: {
      paths: [form.watchPath.trim()],
      fileExtensions: splitValues(form.fileExtensions),
      excludePatterns: splitValues(form.excludePatterns),
      scanInterval: minutesToDuration(form.scanIntervalMinutes),
      changeDetection: form.changeDetection,
      followSymlinks: form.followSymlinks,
      maxFileSize: Number(form.maxFileSizeMB) * 1024 * 1024,
      gitEnabled: form.gitEnabled,
    },

    workSchedule: {
      enabled: form.workScheduleEnabled,
      timezone: form.workScheduleEnabled ? form.timezone.trim() : "",
      workdays: form.workScheduleEnabled ? [...form.workdays] : [],
      startTime: form.workScheduleEnabled ? form.startTime : "",
      endTime: form.workScheduleEnabled ? form.endTime : "",
      pauseOutsideWorkTime:
        form.workScheduleEnabled &&
        form.pauseOutsideWorkTime,
      holidays: [],
    },

    reportConfig: {
      generateSegmentSummary: form.generateSegmentSummary,
      minChangeInterval: form.generateSegmentSummary
        ? minutesToDuration(form.minChangeIntervalMinutes)
        : 0,

      dailyReport: {
        enabled: form.dailyReportEnabled,
        generateMode: form.dailyGenerateMode,
        generateTime:
          form.dailyReportEnabled &&
          form.dailyGenerateMode === "auto"
            ? form.dailyGenerateTime
            : "",
        generateEmptyReport: false,
        includeFileChanges: true,
        includeGitCommits: form.gitEnabled,
        includeBranchChanges: form.gitEnabled,
      },

      weeklyReport: {
        enabled: form.weeklyReportEnabled,
        generateMode: form.weeklyGenerateMode,
        generateWeekday: Number(form.weeklyGenerateWeekday),
        generateTime:
          form.weeklyReportEnabled &&
          form.weeklyGenerateMode === "auto"
            ? form.weeklyGenerateTime
            : "",
        weekStart: Number(form.weekStart),
        includeDailyReports: true,
        includeUnreportedChanges: true,
        generateEmptyReport: false,
      },

      outputDirectory: form.outputDirectory.trim(),
      outputFormats:
        form.dailyReportEnabled || form.weeklyReportEnabled
          ? ["markdown"]
          : [],
      retentionDays: Number(form.retentionDays),
    },

    aiConfig: {
      configId: form.aiConfigId.trim(),
      provider: form.aiProvider.trim(),
      model: form.aiModel.trim(),
      summaryPromptTemplateId: "",
      dailyPromptTemplateId: "",
      weeklyPromptTemplateId: "",
      temperature: Number(form.temperature),
      maxTokens: Number(form.maxTokens),
    },
  };
}

async function submitWorkspace() {
  errorMessage.value = "";

  const validationError = validateForm();
  if (validationError) {
    errorMessage.value = validationError;
    return;
  }

  submitting.value = true;

  try {
    const workspace = await Create(buildRequest());

    emit("created", workspace);
    resetForm();
    emit("close");
  } catch (error) {
    errorMessage.value =
      error?.message ||
      String(error) ||
      "创建工作空间失败";
  } finally {
    submitting.value = false;
  }
}
</script>

<template>
  <Teleport to="body">
    <Transition name="modal">
      <div
        v-if="open"
        class="modal-overlay"
        @mousedown="handleOverlayClick"
      >
        <section
          class="workspace-modal"
          role="dialog"
          aria-modal="true"
          aria-labelledby="workspace-create-title"
        >
          <header class="modal-header">
            <div>
              <span class="modal-icon">
                <BaseIcon name="folder" :size="20" />
              </span>

              <div>
                <h2 id="workspace-create-title">
                  新建工作空间
                </h2>

                <p>
                  配置工作目录、扫描规则和报告生成方式。
                </p>
              </div>
            </div>

            <button
              type="button"
              class="close-button"
              aria-label="关闭"
              :disabled="submitting"
              @click="closeModal"
            >
              ×
            </button>
          </header>

          <form class="workspace-form" @submit.prevent="submitWorkspace">
            <div class="modal-content scrollbar">
              <section class="form-section">
                <div class="section-heading">
                  <span class="step">1</span>

                  <div>
                    <h3>基本信息</h3>
                    <p>设置工作空间名称和需要监听的目录。</p>
                  </div>
                </div>

                <div class="form-grid">
                  <label class="form-item">
                    <span>
                      工作空间名称
                      <strong>*</strong>
                    </span>

                    <input
                      v-model="form.name"
                      type="text"
                      maxlength="100"
                      placeholder="例如：PulseBrief 开发"
                      autofocus
                    />
                  </label>

                  <label class="form-item">
                    <span>
                      监听路径
                      <strong>*</strong>
                    </span>

                    <input
                      v-model="form.watchPath"
                      type="text"
                      placeholder="例如：D:\go_project\PulseBrief"
                    />
                  </label>

                  <label class="form-item form-item-full">
                    <span>描述</span>

                    <textarea
                      v-model="form.description"
                      rows="3"
                      maxlength="500"
                      placeholder="简单描述这个工作空间负责的项目或工作内容"
                    />
                  </label>
                </div>
              </section>

              <section class="form-section">
                <div class="section-heading">
                  <span class="step">2</span>

                  <div>
                    <h3>文件监听</h3>
                    <p>指定扫描间隔、文件类型和变化检测方式。</p>
                  </div>
                </div>

                <div class="form-grid">
                  <label class="form-item">
                    <span>扫描间隔（分钟）</span>

                    <input
                      v-model.number="form.scanIntervalMinutes"
                      type="number"
                      min="1"
                    />
                  </label>

                  <label class="form-item">
                    <span>变化检测方式</span>

                    <select v-model="form.changeDetection">
                      <option value="content_hash">
                        文件内容 Hash
                      </option>

                      <option value="mod_time">
                        文件修改时间
                      </option>

                      <option value="git_diff">
                        Git Diff
                      </option>
                    </select>
                  </label>

                  <label class="form-item">
                    <span>文件后缀</span>

                    <input
                      v-model="form.fileExtensions"
                      type="text"
                      placeholder=".go,.md,.vue"
                    />

                    <small>多个后缀使用英文逗号分隔。</small>
                  </label>

                  <label class="form-item">
                    <span>排除规则</span>

                    <input
                      v-model="form.excludePatterns"
                      type="text"
                      placeholder=".git,node_modules,vendor"
                    />

                    <small>多个目录使用英文逗号分隔。</small>
                  </label>

                  <div class="form-item form-item-full checkbox-list">
                    <label class="checkbox-item">
                      <input
                        v-model="form.gitEnabled"
                        type="checkbox"
                      />

                      <span>启用 Git 感知和分支切换检测</span>
                    </label>

                    <label class="checkbox-item">
                      <input
                        v-model="form.followSymlinks"
                        type="checkbox"
                      />

                      <span>跟随符号链接</span>
                    </label>
                  </div>
                </div>
              </section>

              <section class="form-section">
                <button
                  type="button"
                  class="advanced-toggle"
                  @click="showAdvanced = !showAdvanced"
                >
                  <div>
                    <span class="step muted">
                      <BaseIcon name="settings" :size="15" />
                    </span>

                    <div>
                      <h3>高级配置</h3>
                      <p>工作时间、日报周报和 AI 模型配置。</p>
                    </div>
                  </div>

                  <BaseIcon
                    name="chevronDown"
                    :size="18"
                    :class="{ expanded: showAdvanced }"
                  />
                </button>

                <div v-if="showAdvanced" class="advanced-content">
                  <div class="subsection">
                    <label class="switch-row">
                      <div>
                        <strong>启用工作时间限制</strong>
                        <small>限制扫描任务只在工作时间内运行。</small>
                      </div>

                      <input
                        v-model="form.workScheduleEnabled"
                        type="checkbox"
                      />
                    </label>

                    <div
                      v-if="form.workScheduleEnabled"
                      class="form-grid nested-grid"
                    >
                      <label class="form-item">
                        <span>时区</span>

                        <input
                          v-model="form.timezone"
                          type="text"
                          placeholder="Asia/Shanghai"
                        />
                      </label>

                      <div class="form-item">
                        <span>工作日</span>

                        <div class="weekday-list">
                          <label
                            v-for="day in weekdayOptions"
                            :key="day.value"
                            class="weekday-item"
                          >
                            <input
                              v-model="form.workdays"
                              type="checkbox"
                              :value="day.value"
                            />

                            <span>{{ day.label }}</span>
                          </label>
                        </div>
                      </div>

                      <label class="form-item">
                        <span>开始时间</span>

                        <input
                          v-model="form.startTime"
                          type="time"
                        />
                      </label>

                      <label class="form-item">
                        <span>结束时间</span>

                        <input
                          v-model="form.endTime"
                          type="time"
                        />
                      </label>
                    </div>
                  </div>

                  <div class="subsection">
                    <div class="switch-grid">
                      <label class="switch-row compact">
                        <div>
                          <strong>启用日报</strong>
                          <small>根据当天阶段总结生成日报。</small>
                        </div>

                        <input
                          v-model="form.dailyReportEnabled"
                          type="checkbox"
                        />
                      </label>

                      <label class="switch-row compact">
                        <div>
                          <strong>启用周报</strong>
                          <small>根据每日日报生成周报。</small>
                        </div>

                        <input
                          v-model="form.weeklyReportEnabled"
                          type="checkbox"
                        />
                      </label>
                    </div>

                    <div
                      v-if="form.dailyReportEnabled || form.weeklyReportEnabled"
                      class="form-grid nested-grid"
                    >
                      <label
                        v-if="form.dailyReportEnabled"
                        class="form-item"
                      >
                        <span>日报生成方式</span>

                        <select v-model="form.dailyGenerateMode">
                          <option value="manual">手动生成</option>
                          <option value="auto">自动生成</option>
                        </select>
                      </label>

                      <label
                        v-if="
                          form.dailyReportEnabled &&
                          form.dailyGenerateMode === 'auto'
                        "
                        class="form-item"
                      >
                        <span>日报生成时间</span>

                        <input
                          v-model="form.dailyGenerateTime"
                          type="time"
                        />
                      </label>

                      <label
                        v-if="form.weeklyReportEnabled"
                        class="form-item"
                      >
                        <span>周报生成方式</span>

                        <select v-model="form.weeklyGenerateMode">
                          <option value="manual">手动生成</option>
                          <option value="auto">自动生成</option>
                        </select>
                      </label>

                      <label
                        v-if="form.weeklyReportEnabled"
                        class="form-item"
                      >
                        <span>每周生成日期</span>

                        <select v-model.number="form.weeklyGenerateWeekday">
                          <option
                            v-for="day in weekdayOptions"
                            :key="day.value"
                            :value="day.value"
                          >
                            {{ day.label }}
                          </option>
                        </select>
                      </label>

                      <label class="form-item form-item-full">
                        <span>
                          报告输出目录
                          <strong>*</strong>
                        </span>

                        <input
                          v-model="form.outputDirectory"
                          type="text"
                          placeholder="例如：D:\PulseBrief\reports"
                        />
                      </label>
                    </div>
                  </div>

                  <div class="subsection">
                    <h4>AI 配置</h4>

                    <div class="form-grid">
                      <label class="form-item">
                        <span>服务提供商</span>

                        <select v-model="form.aiProvider">
                          <option value="openai">OpenAI</option>
                          <option value="deepseek">DeepSeek</option>
                          <option value="ollama">Ollama</option>
                        </select>
                      </label>

                      <label class="form-item">
                        <span>模型</span>

                        <input
                          v-model="form.aiModel"
                          type="text"
                          placeholder="gpt-4.1-mini"
                        />
                      </label>
                    </div>
                  </div>
                </div>
              </section>

              <div v-if="errorMessage" class="error-message">
                {{ errorMessage }}
              </div>
            </div>

            <footer class="modal-footer">
              <BaseButton
                variant="ghost"
                :disabled="submitting"
                @click="resetForm"
              >
                重置
              </BaseButton>

              <div>
                <BaseButton
                  variant="secondary"
                  :disabled="submitting"
                  @click="closeModal"
                >
                  取消
                </BaseButton>

                <BaseButton
                  type="submit"
                  icon="plus"
                  :loading="submitting"
                >
                  {{ submitText }}
                </BaseButton>
              </div>
            </footer>
          </form>
        </section>
      </div>
    </Transition>
  </Teleport>
</template>

<style scoped>
.modal-overlay {
  position: fixed;
  z-index: 1000;
  inset: 0;
  display: grid;
  padding: 28px;
  place-items: center;
  background: rgba(15, 23, 42, 0.42);
  backdrop-filter: blur(5px);
}

.workspace-modal {
  display: flex;
  width: min(860px, 100%);
  max-height: min(850px, calc(100vh - 56px));
  flex-direction: column;
  overflow: hidden;
  background: var(--color-surface);
  border: 1px solid rgba(255, 255, 255, 0.8);
  border-radius: 20px;
  box-shadow: 0 30px 80px rgba(15, 23, 42, 0.25);
}

.modal-header {
  display: flex;
  flex: 0 0 auto;
  align-items: flex-start;
  justify-content: space-between;
  padding: 20px 22px;
  border-bottom: 1px solid var(--color-border);
}

.modal-header > div {
  display: flex;
  align-items: center;
  gap: 12px;
}

.modal-icon {
  display: grid;
  width: 42px;
  height: 42px;
  flex: 0 0 42px;
  place-items: center;
  color: var(--color-primary);
  background: var(--color-primary-soft);
  border-radius: 12px;
}

.modal-header h2 {
  margin: 0;
  color: var(--color-text-primary);
  font-size: 18px;
  font-weight: 760;
}

.modal-header p {
  margin: 5px 0 0;
  color: var(--color-text-muted);
  font-size: 11px;
}

.close-button {
  width: 34px;
  height: 34px;
  padding: 0;
  color: var(--color-text-muted);
  font-size: 25px;
  line-height: 1;
  background: transparent;
  border: 0;
  border-radius: 9px;
  cursor: pointer;
}

.close-button:hover:not(:disabled) {
  color: var(--color-text-primary);
  background: var(--color-surface-muted);
}

.workspace-form {
  display: flex;
  min-height: 0;
  flex: 1;
  flex-direction: column;
}

.modal-content {
  min-height: 0;
  padding: 20px 22px;
  overflow: auto;
}

.form-section {
  padding: 18px;
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  border-radius: 14px;
}

.form-section + .form-section {
  margin-top: 13px;
}

.section-heading {
  display: flex;
  align-items: flex-start;
  margin-bottom: 17px;
  gap: 10px;
}

.section-heading h3,
.advanced-toggle h3 {
  margin: 0;
  color: var(--color-text-primary);
  font-size: 13px;
}

.section-heading p,
.advanced-toggle p {
  margin: 4px 0 0;
  color: var(--color-text-muted);
  font-size: 10px;
}

.step {
  display: grid;
  width: 25px;
  height: 25px;
  flex: 0 0 25px;
  place-items: center;
  color: #ffffff;
  font-size: 11px;
  font-weight: 750;
  background: var(--color-primary);
  border-radius: 8px;
}

.step.muted {
  color: var(--color-primary);
  background: var(--color-primary-soft);
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}

.form-item {
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: 7px;
}

.form-item-full {
  grid-column: 1 / -1;
}

.form-item > span {
  color: var(--color-text-secondary);
  font-size: 11px;
  font-weight: 650;
}

.form-item strong {
  color: var(--color-danger);
}

.form-item small {
  color: var(--color-text-muted);
  font-size: 9.5px;
}

.form-item input,
.form-item textarea,
.form-item select {
  width: 100%;
  color: var(--color-text-primary);
  background: #ffffff;
  border: 1px solid var(--color-border-strong);
  border-radius: 9px;
  outline: none;
  transition:
    border-color var(--transition-fast),
    box-shadow var(--transition-fast);
}

.form-item input,
.form-item select {
  height: 39px;
  padding: 0 11px;
}

.form-item textarea {
  min-height: 72px;
  padding: 10px 11px;
  line-height: 1.6;
  resize: vertical;
}

.form-item input:focus,
.form-item textarea:focus,
.form-item select:focus {
  border-color: var(--color-primary);
  box-shadow: 0 0 0 3px rgba(36, 107, 253, 0.1);
}

.checkbox-list {
  display: flex;
  align-items: center;
  flex-direction: row;
  gap: 20px;
}

.checkbox-item {
  display: flex;
  align-items: center;
  gap: 7px;
  color: var(--color-text-secondary);
  font-size: 10.5px;
  cursor: pointer;
}

.checkbox-item input,
.switch-row input,
.weekday-item input {
  width: 15px;
  height: 15px;
  margin: 0;
}

.advanced-toggle {
  display: flex;
  width: 100%;
  align-items: center;
  justify-content: space-between;
  padding: 0;
  background: transparent;
  border: 0;
  cursor: pointer;
}

.advanced-toggle > div {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  text-align: left;
}

.advanced-toggle > svg {
  transition: transform var(--transition-normal);
}

.advanced-toggle > svg.expanded {
  transform: rotate(180deg);
}

.advanced-content {
  padding-top: 17px;
}

.subsection {
  padding: 16px;
  background: var(--color-surface-subtle);
  border: 1px solid #edf0f4;
  border-radius: 11px;
}

.subsection + .subsection {
  margin-top: 11px;
}

.subsection h4 {
  margin: 0 0 12px;
  font-size: 12px;
}

.switch-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 18px;
  cursor: pointer;
}

.switch-row > div {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.switch-row strong {
  font-size: 11px;
}

.switch-row small {
  color: var(--color-text-muted);
  font-size: 9.5px;
}

.switch-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.switch-row.compact {
  padding: 12px;
  background: #ffffff;
  border: 1px solid var(--color-border);
  border-radius: 9px;
}

.nested-grid {
  padding-top: 14px;
}

.weekday-list {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.weekday-item {
  display: flex;
  align-items: center;
  padding: 6px 7px;
  gap: 5px;
  color: var(--color-text-secondary);
  font-size: 9.5px;
  background: #ffffff;
  border: 1px solid var(--color-border);
  border-radius: 7px;
  cursor: pointer;
}

.error-message {
  padding: 11px 13px;
  margin-top: 13px;
  color: #b42318;
  font-size: 11px;
  background: var(--color-danger-soft);
  border: 1px solid #fecdca;
  border-radius: 9px;
}

.modal-footer {
  display: flex;
  flex: 0 0 auto;
  align-items: center;
  justify-content: space-between;
  padding: 14px 22px;
  background: var(--color-surface-subtle);
  border-top: 1px solid var(--color-border);
}

.modal-footer > div {
  display: flex;
  gap: 9px;
}

.modal-enter-active,
.modal-leave-active {
  transition: opacity var(--transition-normal);
}

.modal-enter-active .workspace-modal,
.modal-leave-active .workspace-modal {
  transition:
    opacity var(--transition-normal),
    transform var(--transition-normal);
}

.modal-enter-from,
.modal-leave-to {
  opacity: 0;
}

.modal-enter-from .workspace-modal,
.modal-leave-to .workspace-modal {
  opacity: 0;
  transform: translateY(12px) scale(0.985);
}

@media (max-width: 720px) {
  .modal-overlay {
    padding: 14px;
  }

  .form-grid,
  .switch-grid {
    grid-template-columns: 1fr;
  }

  .form-item-full {
    grid-column: auto;
  }

  .checkbox-list {
    align-items: flex-start;
    flex-direction: column;
  }
}
</style>
