<script setup>
import { computed, reactive, ref } from "vue";
import { Create } from "../../wailsjs/go/wailsapi/WorkspaceAPI";

const submitting = ref(false);
const errorMessage = ref("");
const createdWorkspace = ref(null);

const form = reactive({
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
  outputFormats: ["markdown"],
  retentionDays: 0,

  aiConfigId: "default",
  aiProvider: "openai",
  aiModel: "gpt-4.1-mini",
  temperature: 0.7,
  maxTokens: 4096,
});

const weekdayOptions = [
  { label: "周一", value: 1 },
  { label: "周二", value: 2 },
  { label: "周三", value: 3 },
  { label: "周四", value: 4 },
  { label: "周五", value: 5 },
  { label: "周六", value: 6 },
  { label: "周日", value: 0 },
];

const submitButtonText = computed(() => {
  return submitting.value ? "正在创建..." : "创建工作空间";
});

// Go 的 time.Duration 使用纳秒。
// 1 分钟 = 60 × 1,000,000,000 纳秒。
function minutesToDuration(minutes) {
  return Number(minutes) * 60 * 1_000_000_000;
}

function splitValues(value) {
  return String(value)
      .split(",")
      .map((item) => item.trim())
      .filter(Boolean);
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
      timezone: form.workScheduleEnabled
          ? form.timezone.trim()
          : "",
      workdays: form.workScheduleEnabled
          ? [...form.workdays]
          : [],
      startTime: form.workScheduleEnabled
          ? form.startTime
          : "",
      endTime: form.workScheduleEnabled
          ? form.endTime
          : "",
      pauseOutsideWorkTime:
          form.workScheduleEnabled &&
          form.pauseOutsideWorkTime,
      holidays: [],
    },

    reportConfig: {
      generateSegmentSummary:
      form.generateSegmentSummary,

      minChangeInterval: form.generateSegmentSummary
          ? minutesToDuration(
              form.minChangeIntervalMinutes,
          )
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
        generateWeekday: Number(
            form.weeklyGenerateWeekday,
        ),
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
          form.dailyReportEnabled ||
          form.weeklyReportEnabled
              ? [...form.outputFormats]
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

  if (
      form.changeDetection === "git_diff" &&
      !form.gitEnabled
  ) {
    return "使用 Git Diff 检测时必须启用 Git 感知";
  }

  if (
      form.workScheduleEnabled &&
      form.workdays.length === 0
  ) {
    return "请至少选择一个工作日";
  }

  if (
      (form.dailyReportEnabled ||
          form.weeklyReportEnabled) &&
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

async function submitWorkspace() {
  errorMessage.value = "";
  createdWorkspace.value = null;

  const validationError = validateForm();
  if (validationError) {
    errorMessage.value = validationError;
    return;
  }

  submitting.value = true;

  try {
    const request = buildRequest();

    const result = await Create(request);

    createdWorkspace.value = result;
  } catch (error) {
    errorMessage.value =
        error?.message ||
        String(error) ||
        "创建工作空间失败";
  } finally {
    submitting.value = false;
  }
}

function resetForm() {
  form.name = "";
  form.description = "";
  form.watchPath = "";
  errorMessage.value = "";
  createdWorkspace.value = null;
}
</script>

<template>
  <main class="page">
    <section class="page-header">
      <div>
        <h1>创建工作空间</h1>
        <p>
          配置需要监听的工作目录、扫描规则和报告生成方式。
        </p>
      </div>
    </section>

    <form
        class="workspace-form"
        @submit.prevent="submitWorkspace"
    >
      <section class="form-card">
        <div class="card-header">
          <span class="step">1</span>

          <div>
            <h2>基本信息</h2>
            <p>设置工作空间名称和用途说明。</p>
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
                placeholder="例如：PulseBrief 开发"
                maxlength="100"
            />
          </label>

          <label class="form-item form-item-full">
            <span>描述</span>

            <textarea
                v-model="form.description"
                placeholder="简单描述这个工作空间负责的项目或工作内容"
                rows="3"
                maxlength="500"
            />
          </label>
        </div>
      </section>

      <section class="form-card">
        <div class="card-header">
          <span class="step">2</span>

          <div>
            <h2>文件监听</h2>
            <p>指定需要扫描的工作目录和变化检测规则。</p>
          </div>
        </div>

        <div class="form-grid">
          <label class="form-item form-item-full">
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

          <label class="form-item">
            <span>文件后缀</span>

            <input
                v-model="form.fileExtensions"
                type="text"
                placeholder=".go,.md,.vue"
            />

            <small>使用英文逗号分隔，留空表示不过滤。</small>
          </label>

          <label class="form-item">
            <span>排除规则</span>

            <input
                v-model="form.excludePatterns"
                type="text"
                placeholder=".git,node_modules,vendor"
            />

            <small>使用英文逗号分隔。</small>
          </label>

          <label class="form-item">
            <span>扫描间隔（分钟）</span>

            <input
                v-model.number="form.scanIntervalMinutes"
                type="number"
                min="1"
            />
          </label>

          <label class="form-item">
            <span>最大文件大小（MB）</span>

            <input
                v-model.number="form.maxFileSizeMB"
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

          <div class="form-item checkbox-group">
            <label class="checkbox-item">
              <input
                  v-model="form.gitEnabled"
                  type="checkbox"
              />

              <span>启用 Git 感知</span>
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

      <section class="form-card">
        <div class="card-header">
          <span class="step">3</span>

          <div>
            <h2>工作时间</h2>
            <p>可以限制扫描任务只在工作时间内运行。</p>
          </div>
        </div>

        <label class="switch-row">
          <div>
            <strong>启用工作时间限制</strong>
            <small>
              关闭后，文件扫描不受工作时间限制。
            </small>
          </div>

          <input
              v-model="form.workScheduleEnabled"
              type="checkbox"
          />
        </label>

        <div
            v-if="form.workScheduleEnabled"
            class="form-grid nested-section"
        >
          <label class="form-item">
            <span>时区</span>

            <input
                v-model="form.timezone"
                type="text"
                placeholder="Asia/Shanghai"
            />
          </label>

          <div class="form-item form-item-full">
            <span class="field-label">工作日</span>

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

          <label class="checkbox-item form-item-full">
            <input
                v-model="form.pauseOutsideWorkTime"
                type="checkbox"
            />

            <span>非工作时间暂停扫描</span>
          </label>
        </div>
      </section>

      <section class="form-card">
        <div class="card-header">
          <span class="step">4</span>

          <div>
            <h2>报告配置</h2>
            <p>配置阶段总结、日报和周报。</p>
          </div>
        </div>

        <label class="switch-row">
          <div>
            <strong>生成阶段性工作总结</strong>
            <small>
              检测到文件变化后生成本阶段工作摘要。
            </small>
          </div>

          <input
              v-model="form.generateSegmentSummary"
              type="checkbox"
          />
        </label>

        <div
            v-if="form.generateSegmentSummary"
            class="nested-section single-column"
        >
          <label class="form-item">
            <span>变化合并间隔（分钟）</span>

            <input
                v-model.number="
                form.minChangeIntervalMinutes
              "
                type="number"
                min="1"
            />
          </label>
        </div>

        <div class="report-block">
          <label class="switch-row">
            <div>
              <strong>启用日报</strong>
              <small>根据当天的阶段总结生成日报。</small>
            </div>

            <input
                v-model="form.dailyReportEnabled"
                type="checkbox"
            />
          </label>

          <div
              v-if="form.dailyReportEnabled"
              class="form-grid nested-section"
          >
            <label class="form-item">
              <span>生成方式</span>

              <select
                  v-model="form.dailyGenerateMode"
              >
                <option value="manual">
                  手动生成
                </option>

                <option value="auto">
                  自动生成
                </option>
              </select>
            </label>

            <label
                v-if="
                form.dailyGenerateMode === 'auto'
              "
                class="form-item"
            >
              <span>生成时间</span>

              <input
                  v-model="form.dailyGenerateTime"
                  type="time"
              />
            </label>
          </div>
        </div>

        <div class="report-block">
          <label class="switch-row">
            <div>
              <strong>启用周报</strong>
              <small>根据每日日报生成本周工作总结。</small>
            </div>

            <input
                v-model="form.weeklyReportEnabled"
                type="checkbox"
            />
          </label>

          <div
              v-if="form.weeklyReportEnabled"
              class="form-grid nested-section"
          >
            <label class="form-item">
              <span>生成方式</span>

              <select
                  v-model="form.weeklyGenerateMode"
              >
                <option value="manual">
                  手动生成
                </option>

                <option value="auto">
                  自动生成
                </option>
              </select>
            </label>

            <label class="form-item">
              <span>每周生成日期</span>

              <select
                  v-model.number="
                  form.weeklyGenerateWeekday
                "
              >
                <option
                    v-for="day in weekdayOptions"
                    :key="day.value"
                    :value="day.value"
                >
                  {{ day.label }}
                </option>
              </select>
            </label>

            <label
                v-if="
                form.weeklyGenerateMode === 'auto'
              "
                class="form-item"
            >
              <span>生成时间</span>

              <input
                  v-model="form.weeklyGenerateTime"
                  type="time"
              />
            </label>

            <label class="form-item">
              <span>每周起始日</span>

              <select v-model.number="form.weekStart">
                <option
                    v-for="day in weekdayOptions"
                    :key="day.value"
                    :value="day.value"
                >
                  {{ day.label }}
                </option>
              </select>
            </label>
          </div>
        </div>

        <div
            v-if="
            form.dailyReportEnabled ||
            form.weeklyReportEnabled
          "
            class="form-grid nested-section"
        >
          <label class="form-item form-item-full">
            <span>报告输出目录</span>

            <input
                v-model="form.outputDirectory"
                type="text"
                placeholder="例如：D:\PulseBrief\reports"
            />
          </label>

          <label class="form-item">
            <span>历史保留天数</span>

            <input
                v-model.number="form.retentionDays"
                type="number"
                min="0"
            />

            <small>填写 0 表示永久保留。</small>
          </label>
        </div>
      </section>

      <section class="form-card">
        <div class="card-header">
          <span class="step">5</span>

          <div>
            <h2>AI 配置</h2>
            <p>设置该工作空间使用的 AI 模型。</p>
          </div>
        </div>

        <div class="form-grid">
          <label class="form-item">
            <span>
              配置 ID
              <strong>*</strong>
            </span>

            <input
                v-model="form.aiConfigId"
                type="text"
                placeholder="default"
            />
          </label>

          <label class="form-item">
            <span>
              服务提供商
              <strong>*</strong>
            </span>

            <select v-model="form.aiProvider">
              <option value="openai">OpenAI</option>
              <option value="deepseek">DeepSeek</option>
              <option value="ollama">Ollama</option>
            </select>
          </label>

          <label class="form-item">
            <span>
              模型
              <strong>*</strong>
            </span>

            <input
                v-model="form.aiModel"
                type="text"
                placeholder="gpt-4.1-mini"
            />
          </label>

          <label class="form-item">
            <span>生成温度</span>

            <input
                v-model.number="form.temperature"
                type="number"
                min="0"
                max="2"
                step="0.1"
            />
          </label>

          <label class="form-item">
            <span>最大 Token 数</span>

            <input
                v-model.number="form.maxTokens"
                type="number"
                min="1"
            />
          </label>
        </div>
      </section>

      <div
          v-if="errorMessage"
          class="message message-error"
      >
        {{ errorMessage }}
      </div>

      <div
          v-if="createdWorkspace"
          class="message message-success"
      >
        <strong>工作空间创建成功</strong>

        <span>
          {{ createdWorkspace.name }}
          ·
          {{ createdWorkspace.id }}
        </span>
      </div>

      <div class="form-actions">
        <button
            type="button"
            class="button button-secondary"
            :disabled="submitting"
            @click="resetForm"
        >
          清空
        </button>

        <button
            type="submit"
            class="button button-primary"
            :disabled="submitting"
        >
          {{ submitButtonText }}
        </button>
      </div>
    </form>
  </main>
</template>

<style scoped>
* {
  box-sizing: border-box;
}

.page {
  min-height: 100vh;
  padding: 32px;
  color: #1f2937;
  background: #f5f7fa;
}

.page-header {
  width: min(920px, 100%);
  margin: 0 auto 24px;
}

.page-header h1 {
  margin: 0;
  font-size: 28px;
  color: #111827;
}

.page-header p {
  margin: 8px 0 0;
  color: #6b7280;
  font-size: 14px;
}

.workspace-form {
  width: min(920px, 100%);
  margin: 0 auto;
}

.form-card {
  padding: 24px;
  margin-bottom: 18px;
  background: #ffffff;
  border: 1px solid #e5e7eb;
  border-radius: 12px;
  box-shadow: 0 4px 16px rgba(15, 23, 42, 0.04);
}

.card-header {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  margin-bottom: 22px;
}

.card-header h2 {
  margin: 0;
  font-size: 18px;
  color: #111827;
}

.card-header p {
  margin: 5px 0 0;
  color: #6b7280;
  font-size: 13px;
}

.step {
  display: inline-flex;
  flex: 0 0 28px;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  color: #ffffff;
  font-size: 13px;
  font-weight: 700;
  background: #2563eb;
  border-radius: 8px;
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 18px;
}

.single-column {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  max-width: 420px;
}

.form-item {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.form-item-full {
  grid-column: 1 / -1;
}

.form-item > span,
.field-label {
  color: #374151;
  font-size: 13px;
  font-weight: 600;
}

.form-item strong {
  color: #dc2626;
}

.form-item small,
.switch-row small {
  color: #9ca3af;
  font-size: 12px;
}

input,
textarea,
select {
  width: 100%;
  color: #111827;
  font: inherit;
  background: #ffffff;
  border: 1px solid #d1d5db;
  border-radius: 7px;
  outline: none;
  transition:
      border-color 0.15s ease,
      box-shadow 0.15s ease;
}

input,
select {
  height: 40px;
  padding: 0 12px;
}

textarea {
  min-height: 88px;
  padding: 10px 12px;
  resize: vertical;
}

input:focus,
textarea:focus,
select:focus {
  border-color: #2563eb;
  box-shadow: 0 0 0 3px rgba(37, 99, 235, 0.12);
}

.checkbox-group {
  justify-content: flex-end;
  padding-bottom: 6px;
}

.checkbox-item {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #374151;
  font-size: 13px;
  cursor: pointer;
}

.checkbox-item input,
.switch-row input,
.weekday-item input {
  width: 16px;
  height: 16px;
  margin: 0;
}

.switch-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 24px;
  cursor: pointer;
}

.switch-row > div {
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.nested-section {
  padding: 20px;
  margin-top: 18px;
  background: #f9fafb;
  border: 1px solid #edf0f3;
  border-radius: 9px;
}

.report-block {
  padding-top: 20px;
  margin-top: 20px;
  border-top: 1px solid #e5e7eb;
}

.weekday-list {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.weekday-item {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 10px;
  color: #374151;
  font-size: 13px;
  background: #ffffff;
  border: 1px solid #d1d5db;
  border-radius: 7px;
  cursor: pointer;
}

.message {
  display: flex;
  flex-direction: column;
  gap: 5px;
  padding: 14px 16px;
  margin-bottom: 16px;
  font-size: 13px;
  border-radius: 8px;
}

.message-error {
  color: #991b1b;
  background: #fef2f2;
  border: 1px solid #fecaca;
}

.message-success {
  color: #166534;
  background: #f0fdf4;
  border: 1px solid #bbf7d0;
}

.form-actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  padding: 6px 0 24px;
}

.button {
  min-width: 110px;
  height: 40px;
  padding: 0 20px;
  font-weight: 600;
  border-radius: 8px;
  cursor: pointer;
  transition:
      opacity 0.15s ease,
      transform 0.15s ease;
}

.button:hover:not(:disabled) {
  transform: translateY(-1px);
}

.button:disabled {
  cursor: not-allowed;
  opacity: 0.6;
}

.button-primary {
  color: #ffffff;
  background: #2563eb;
  border: 1px solid #2563eb;
}

.button-secondary {
  color: #374151;
  background: #ffffff;
  border: 1px solid #d1d5db;
}

@media (max-width: 700px) {
  .page {
    padding: 18px;
  }

  .form-card {
    padding: 18px;
  }

  .form-grid {
    grid-template-columns: 1fr;
  }

  .form-item-full {
    grid-column: auto;
  }

  .form-actions {
    flex-direction: column-reverse;
  }

  .button {
    width: 100%;
  }
}
</style>