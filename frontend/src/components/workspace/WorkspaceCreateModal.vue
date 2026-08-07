<script setup>
import {
  computed,
  nextTick,
  onBeforeUnmount,
  reactive,
  ref,
  watch,
} from "vue";
import { gsap } from "gsap";

import {
  createWorkspace,
  selectWorkspaceWatchPath,
} from "../../api/workspace";

import BaseButton from "../common/BaseButton.vue";
import BaseIcon from "../common/BaseIcon.vue";

const props = defineProps({
  open: {
    type: Boolean,
    default: false,
  },
});

const emit = defineEmits(["close", "created"]);

const modalShell = ref(null);
const scrollArea = ref(null);
const advancedPanel = ref(null);
const submitting = ref(false);
const errorMessage = ref("");
const showAdvanced = ref(true);
const pathPickerIndex = ref(-1);
const pathPickerLoading = ref(false);
let animationContext;

const defaultForm = () => ({
  name: "",
  description: "",
  watchPaths: [""],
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
  { label: "周一", shortLabel: "一", value: 1 },
  { label: "周二", shortLabel: "二", value: 2 },
  { label: "周三", shortLabel: "三", value: 3 },
  { label: "周四", shortLabel: "四", value: 4 },
  { label: "周五", shortLabel: "五", value: 5 },
  { label: "周六", shortLabel: "六", value: 6 },
  { label: "周日", shortLabel: "日", value: 0 },
];

const detectionOptions = [
  { label: "内容哈希", value: "content_hash" },
  { label: "修改时间", value: "mod_time" },
  { label: "Git Diff", value: "git_diff" },
];

const submitText = computed(() => {
  return submitting.value ? "正在创建..." : "创建工作空间";
});

const normalizedPaths = computed(() => {
  return form.watchPaths.map((path) => path.trim()).filter(Boolean);
});

const detectionLabel = computed(() => {
  return detectionOptions.find(
    (option) => option.value === form.changeDetection,
  )?.label || "未设置";
});

const scheduleSummary = computed(() => {
  if (!form.workScheduleEnabled) {
    return "不限工作时间";
  }

  const days = weekdayOptions
    .filter((day) => form.workdays.includes(day.value))
    .map((day) => day.shortLabel)
    .join("、");

  return `周${days || "未选"} ${form.startTime}-${form.endTime}`;
});

const dailySummary = computed(() => {
  if (!form.dailyReportEnabled) {
    return "未启用";
  }

  return form.dailyGenerateMode === "auto"
    ? `每天 ${form.dailyGenerateTime}`
    : "手动生成";
});

const weeklySummary = computed(() => {
  if (!form.weeklyReportEnabled) {
    return "未启用";
  }

  const day = weekdayOptions.find(
    (item) => item.value === form.weeklyGenerateWeekday,
  )?.label;

  return form.weeklyGenerateMode === "auto"
    ? `${day || "每周"} ${form.weeklyGenerateTime}`
    : "手动生成";
});

const readinessChecks = computed(() => [
  { label: "工作空间名称已填写", ready: Boolean(form.name.trim()) },
  { label: "至少配置一个监听路径", ready: normalizedPaths.value.length > 0 },
  {
    label: "扫描与文件规则有效",
    ready:
      Number(form.scanIntervalMinutes) > 0 &&
      Number(form.maxFileSizeMB) > 0 &&
      !(form.changeDetection === "git_diff" && !form.gitEnabled),
  },
  {
    label: "工作时间配置有效",
    ready: !form.workScheduleEnabled || form.workdays.length > 0,
  },
  {
    label: "报告输出规则有效",
    ready:
      (!form.dailyReportEnabled && !form.weeklyReportEnabled) ||
      Boolean(form.outputDirectory.trim()),
  },
  {
    label: "AI 配置已选择",
    ready: Boolean(
      form.aiConfigId.trim() &&
      form.aiProvider.trim() &&
      form.aiModel.trim(),
    ),
  },
]);

const readinessCount = computed(() => {
  return readinessChecks.value.filter((item) => item.ready).length;
});

const readinessPercent = computed(() => {
  return Math.round(
    (readinessCount.value / readinessChecks.value.length) * 100,
  );
});

watch(
  () => props.open,
  async (open) => {
    if (!open) {
      document.body.style.overflow = "";
      animationContext?.revert();
      return;
    }

    errorMessage.value = "";
    document.body.style.overflow = "hidden";
    await nextTick();

    animationContext = gsap.context(() => {
      gsap.fromTo(
        modalShell.value,
        { opacity: 0, y: 18, scale: 0.992 },
        { opacity: 1, y: 0, scale: 1, duration: 0.42, ease: "power3.out" },
      );
      gsap.fromTo(
        ".motion-panel",
        { opacity: 0, y: 14 },
        {
          opacity: 1,
          y: 0,
          duration: 0.38,
          stagger: 0.045,
          delay: 0.08,
          ease: "power2.out",
        },
      );
      gsap.fromTo(
        ".preview-item",
        { opacity: 0, x: 12, scale: 0.96 },
        {
          opacity: 1,
          x: 0,
          scale: 1,
          duration: 0.34,
          stagger: 0.035,
          delay: 0.2,
          ease: "power2.out",
        },
      );
    }, modalShell.value);
  },
);

onBeforeUnmount(() => {
  document.body.style.overflow = "";
  animationContext?.revert();
});

function minutesToDuration(minutes) {
  return Number(minutes) * 60 * 1_000_000_000;
}

function splitValues(value) {
  return String(value)
    .split(",")
    .map((item) => item.trim())
    .filter(Boolean);
}

function addWatchPath() {
  form.watchPaths.push("");
  nextTick(() => {
    const inputs = modalShell.value?.querySelectorAll(".path-input");
    inputs?.[inputs.length - 1]?.focus();
  });
}

function removeWatchPath(index) {
  if (form.watchPaths.length === 1) {
    form.watchPaths[0] = "";
    return;
  }

  form.watchPaths.splice(index, 1);
}

function togglePathPicker(index) {
  if (!pathPickerLoading.value) {
    pathPickerIndex.value = pathPickerIndex.value === index ? -1 : index;
  }
}

async function chooseWatchPath(index, pathType) {
  errorMessage.value = "";
  pathPickerLoading.value = true;

  try {
    const selectedPath = await selectWorkspaceWatchPath(pathType);
    if (selectedPath) {
      form.watchPaths[index] = selectedPath;
    }
    pathPickerIndex.value = -1;
  } catch (error) {
    errorMessage.value =
      error?.message || String(error) || "打开路径选择器失败";
  } finally {
    pathPickerLoading.value = false;
  }
}

function resetForm() {
  Object.assign(form, defaultForm());
  errorMessage.value = "";
  showAdvanced.value = true;
  pathPickerIndex.value = -1;
  scrollArea.value?.scrollTo({ top: 0, behavior: "smooth" });
}

function closeModal() {
  if (!submitting.value) {
    emit("close");
  }
}

async function toggleAdvanced() {
  if (showAdvanced.value) {
    await gsap.to(advancedPanel.value, {
      height: 0,
      opacity: 0,
      duration: 0.25,
      ease: "power2.inOut",
    });
    showAdvanced.value = false;
    return;
  }

  showAdvanced.value = true;
  await nextTick();
  gsap.fromTo(
    advancedPanel.value,
    { height: 0, opacity: 0 },
    { height: "auto", opacity: 1, duration: 0.34, ease: "power3.out" },
  );
}

function validateForm() {
  if (!form.name.trim()) {
    return "请输入工作空间名称";
  }
  if (normalizedPaths.value.length === 0) {
    return "请至少输入一个需要监听的文件或目录";
  }
  if (Number(form.scanIntervalMinutes) <= 0) {
    return "扫描间隔必须大于 0";
  }
  if (Number(form.maxFileSizeMB) <= 0) {
    return "最大文件大小必须大于 0";
  }
  if (form.changeDetection === "git_diff" && !form.gitEnabled) {
    return "使用 Git Diff 检测时必须启用 Git 仓库感知";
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
  if (!form.aiConfigId.trim() || !form.aiProvider.trim() || !form.aiModel.trim()) {
    return "请完整填写 AI 配置";
  }
  return "";
}

function buildRequest() {
  return {
    name: form.name.trim(),
    description: form.description.trim(),
    watchConfig: {
      paths: normalizedPaths.value,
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
        form.workScheduleEnabled && form.pauseOutsideWorkTime,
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
          form.dailyReportEnabled && form.dailyGenerateMode === "auto"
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
          form.weeklyReportEnabled && form.weeklyGenerateMode === "auto"
            ? form.weeklyGenerateTime
            : "",
        weekStart: Number(form.weekStart),
        includeDailyReports: true,
        includeUnreportedChanges: true,
        generateEmptyReport: false,
      },
      outputDirectory: form.outputDirectory.trim(),
      outputFormats:
        form.dailyReportEnabled || form.weeklyReportEnabled ? ["markdown"] : [],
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
    scrollArea.value?.scrollTo({ top: 0, behavior: "smooth" });
    return;
  }

  submitting.value = true;

  try {
    const workspace = await createWorkspace(buildRequest());
    emit("created", workspace);
    resetForm();
    emit("close");
  } catch (error) {
    errorMessage.value = error?.message || String(error) || "创建工作空间失败";
    scrollArea.value?.scrollTo({ top: 0, behavior: "smooth" });
  } finally {
    submitting.value = false;
  }
}
</script>

<template>
  <Teleport to="body">
    <div v-if="open" class="workspace-overlay">
      <section
        ref="modalShell"
        class="workspace-studio"
        role="dialog"
        aria-modal="true"
        aria-labelledby="workspace-create-title"
      >
        <header class="studio-header">
          <div class="title-group">
            <button
              type="button"
              class="back-button"
              aria-label="返回仪表盘"
              :disabled="submitting"
              @click="closeModal"
            >
              <BaseIcon name="arrowRight" :size="18" />
            </button>

            <div>
              <div class="breadcrumb">
                <span>我的工作空间</span>
                <span>/</span>
                <strong>新建</strong>
              </div>
              <h2 id="workspace-create-title">新建工作空间</h2>
              <p>配置文件监听、工作时间、报告与 AI 生成规则</p>
            </div>
          </div>

          <div class="header-progress" aria-label="创建前检查进度">
            <div>
              <span>配置完成度</span>
              <strong>{{ readinessCount }}/{{ readinessChecks.length }}</strong>
            </div>
            <span class="progress-track">
              <span :style="{ width: `${readinessPercent}%` }" />
            </span>
          </div>

          <button
            type="button"
            class="close-button"
            aria-label="关闭"
            :disabled="submitting"
            @click="closeModal"
          >
            <BaseIcon name="x" :size="20" />
          </button>
        </header>

        <form class="studio-form" @submit.prevent="submitWorkspace">
          <div ref="scrollArea" class="studio-scroll scrollbar">
            <div v-if="errorMessage" class="error-banner" role="alert">
              <span class="error-icon">!</span>
              <span>{{ errorMessage }}</span>
            </div>

            <div class="studio-grid">
              <main class="configuration-column">
                <section class="config-panel motion-panel basic-panel">
                  <div class="panel-heading">
                    <div>
                      <span class="panel-icon blue">
                        <BaseIcon name="building" :size="17" />
                      </span>
                      <div>
                        <h3>基础信息</h3>
                        <p>用于识别这个工作空间及其负责的项目。</p>
                      </div>
                    </div>
                    <span class="initial-status"><i /> 创建后启用</span>
                  </div>

                  <div class="form-grid columns-12">
                    <label class="field span-5">
                      <span>工作空间名称 <strong>*</strong></span>
                      <input
                        v-model="form.name"
                        type="text"
                        maxlength="100"
                        placeholder="例如：PulseBrief 后端开发"
                        autofocus
                      />
                    </label>

                    <label class="field span-7">
                      <span>工作空间描述</span>
                      <input
                        v-model="form.description"
                        type="text"
                        maxlength="500"
                        placeholder="简要说明项目职责和报告目标"
                      />
                    </label>
                  </div>
                </section>

                <section class="config-panel motion-panel watcher-panel">
                  <div class="panel-heading">
                    <div>
                      <span class="panel-icon amber">
                        <BaseIcon name="folder" :size="17" />
                      </span>
                      <div>
                        <h3>文件监听配置</h3>
                        <p>设置监听范围、扫描策略和文件过滤规则。</p>
                      </div>
                    </div>
                  </div>

                  <div class="watcher-layout">
                    <div class="path-area">
                      <div class="field-label">监听路径 <strong>*</strong></div>
                      <div class="path-list">
                        <div
                          v-for="(_, index) in form.watchPaths"
                          :key="index"
                          class="path-row"
                        >
                          <span class="drag-handle" aria-hidden="true">⋮⋮</span>
                          <div class="path-picker-shell">
                            <input
                              v-model="form.watchPaths[index]"
                              class="path-input"
                              type="text"
                              readonly
                              :placeholder="index === 0 ? '点击选择文件或文件夹' : '选择另一个监听路径'"
                              @click="togglePathPicker(index)"
                            />
                            <button
                              type="button"
                              class="path-browse-button"
                              aria-label="选择监听路径"
                              :disabled="pathPickerLoading"
                              @click="togglePathPicker(index)"
                            >
                              <BaseIcon name="folder" :size="15" />
                            </button>

                            <div
                              v-if="pathPickerIndex === index"
                              class="path-kind-menu"
                            >
                              <button
                                type="button"
                                :disabled="pathPickerLoading"
                                @click="chooseWatchPath(index, 'directory')"
                              >
                                <span class="path-kind-icon amber">
                                  <BaseIcon name="folder" :size="16" />
                                </span>
                                <span>
                                  <strong>选择文件夹</strong>
                                  <small>监听目录内的文件变化</small>
                                </span>
                              </button>
                              <button
                                type="button"
                                :disabled="pathPickerLoading"
                                @click="chooseWatchPath(index, 'file')"
                              >
                                <span class="path-kind-icon blue">
                                  <BaseIcon name="file" :size="16" />
                                </span>
                                <span>
                                  <strong>选择文件</strong>
                                  <small>只监听指定文件</small>
                                </span>
                              </button>
                            </div>
                          </div>
                          <button
                            type="button"
                            class="icon-action danger"
                            :aria-label="`移除监听路径 ${index + 1}`"
                            @click="removeWatchPath(index)"
                          >
                            <BaseIcon name="trash" :size="15" />
                          </button>
                        </div>
                      </div>
                      <button type="button" class="add-path" @click="addWatchPath">
                        <BaseIcon name="plus" :size="14" />
                        添加路径
                      </button>

                      <div class="filter-grid">
                        <label class="field">
                          <span>文件后缀</span>
                          <input
                            v-model="form.fileExtensions"
                            type="text"
                            placeholder=".go,.md,.vue"
                          />
                          <small>使用英文逗号分隔多个后缀</small>
                        </label>
                        <label class="field">
                          <span>排除规则</span>
                          <input
                            v-model="form.excludePatterns"
                            type="text"
                            placeholder=".git,node_modules,vendor"
                          />
                          <small>目录名或匹配规则，使用逗号分隔</small>
                        </label>
                      </div>
                    </div>

                    <div class="scan-area">
                      <div class="compact-grid">
                        <label class="field">
                          <span>扫描间隔</span>
                          <div class="input-unit">
                            <input
                              v-model.number="form.scanIntervalMinutes"
                              type="number"
                              min="1"
                            />
                            <span>分钟</span>
                          </div>
                        </label>
                        <label class="field">
                          <span>最大文件大小</span>
                          <div class="input-unit">
                            <input
                              v-model.number="form.maxFileSizeMB"
                              type="number"
                              min="1"
                            />
                            <span>MB</span>
                          </div>
                        </label>
                      </div>

                      <div class="field-block">
                        <span class="field-label">变化检测方式</span>
                        <div class="segment-control">
                          <button
                            v-for="option in detectionOptions"
                            :key="option.value"
                            type="button"
                            :class="{ active: form.changeDetection === option.value }"
                            @click="form.changeDetection = option.value"
                          >
                            {{ option.label }}
                          </button>
                        </div>
                      </div>

                      <div class="toggle-list">
                        <label class="toggle-row">
                          <span>
                            <strong>启用 Git 仓库感知</strong>
                            <small>跟踪提交与分支切换</small>
                          </span>
                          <input v-model="form.gitEnabled" type="checkbox" />
                          <i class="switch-control" />
                        </label>
                        <label class="toggle-row">
                          <span>
                            <strong>跟随符号链接</strong>
                            <small>扫描链接指向的实际目录</small>
                          </span>
                          <input v-model="form.followSymlinks" type="checkbox" />
                          <i class="switch-control" />
                        </label>
                      </div>
                    </div>
                  </div>
                </section>

                <section class="config-panel motion-panel advanced-shell">
                  <button
                    type="button"
                    class="advanced-heading"
                    :aria-expanded="showAdvanced"
                    @click="toggleAdvanced"
                  >
                    <span>
                      <span class="panel-icon violet">
                        <BaseIcon name="settings" :size="17" />
                      </span>
                      <span>
                        <strong>自动化与 AI 配置</strong>
                        <small>工作时间、报告计划和模型参数</small>
                      </span>
                    </span>
                    <BaseIcon
                      name="chevronDown"
                      :size="18"
                      :class="{ rotated: showAdvanced }"
                    />
                  </button>

                  <div v-if="showAdvanced" ref="advancedPanel" class="advanced-content">
                    <section class="settings-band schedule-band">
                      <div class="band-heading">
                        <div>
                          <BaseIcon name="clock" :size="17" />
                          <h4>工作时间</h4>
                        </div>
                        <label class="inline-switch">
                          <span>启用限制</span>
                          <input v-model="form.workScheduleEnabled" type="checkbox" />
                          <i class="switch-control" />
                        </label>
                      </div>

                      <div class="schedule-grid" :class="{ disabled: !form.workScheduleEnabled }">
                        <label class="field timezone-field">
                          <span>时区</span>
                          <select v-model="form.timezone" :disabled="!form.workScheduleEnabled">
                            <option value="Asia/Shanghai">Asia/Shanghai</option>
                            <option value="Asia/Tokyo">Asia/Tokyo</option>
                            <option value="UTC">UTC</option>
                          </select>
                        </label>

                        <div class="weekday-field">
                          <span class="field-label">工作日</span>
                          <div class="weekday-list">
                            <label
                              v-for="day in weekdayOptions"
                              :key="day.value"
                              class="weekday-option"
                              :class="{ selected: form.workdays.includes(day.value) }"
                            >
                              <input
                                v-model="form.workdays"
                                type="checkbox"
                                :value="day.value"
                                :disabled="!form.workScheduleEnabled"
                              />
                              <span>{{ day.shortLabel }}</span>
                            </label>
                          </div>
                        </div>

                        <label class="field">
                          <span>开始时间</span>
                          <input
                            v-model="form.startTime"
                            type="time"
                            :disabled="!form.workScheduleEnabled"
                          />
                        </label>
                        <label class="field">
                          <span>结束时间</span>
                          <input
                            v-model="form.endTime"
                            type="time"
                            :disabled="!form.workScheduleEnabled"
                          />
                        </label>
                        <label class="inline-switch pause-switch">
                          <span>非工作时间暂停扫描</span>
                          <input
                            v-model="form.pauseOutsideWorkTime"
                            type="checkbox"
                            :disabled="!form.workScheduleEnabled"
                          />
                          <i class="switch-control" />
                        </label>
                      </div>
                    </section>

                    <section class="settings-band reports-band">
                      <div class="band-heading">
                        <div>
                          <BaseIcon name="daily" :size="17" />
                          <h4>报告生成</h4>
                        </div>
                        <label class="inline-switch">
                          <span>阶段总结</span>
                          <input v-model="form.generateSegmentSummary" type="checkbox" />
                          <i class="switch-control" />
                        </label>
                      </div>

                      <div class="report-grid">
                        <div class="report-column">
                          <label class="report-title">
                            <span>
                              <strong>日报配置</strong>
                              <small>按天汇总阶段总结</small>
                            </span>
                            <input v-model="form.dailyReportEnabled" type="checkbox" />
                            <i class="switch-control" />
                          </label>
                          <div :class="{ disabled: !form.dailyReportEnabled }">
                            <label class="field">
                              <span>生成方式</span>
                              <select
                                v-model="form.dailyGenerateMode"
                                :disabled="!form.dailyReportEnabled"
                              >
                                <option value="manual">手动生成</option>
                                <option value="auto">自动生成</option>
                              </select>
                            </label>
                            <label v-if="form.dailyGenerateMode === 'auto'" class="field">
                              <span>生成时间</span>
                              <input
                                v-model="form.dailyGenerateTime"
                                type="time"
                                :disabled="!form.dailyReportEnabled"
                              />
                            </label>
                          </div>
                        </div>

                        <div class="report-column">
                          <label class="report-title">
                            <span>
                              <strong>周报配置</strong>
                              <small>按周聚合日报内容</small>
                            </span>
                            <input v-model="form.weeklyReportEnabled" type="checkbox" />
                            <i class="switch-control" />
                          </label>
                          <div :class="{ disabled: !form.weeklyReportEnabled }">
                            <label class="field">
                              <span>生成方式</span>
                              <select
                                v-model="form.weeklyGenerateMode"
                                :disabled="!form.weeklyReportEnabled"
                              >
                                <option value="manual">手动生成</option>
                                <option value="auto">自动生成</option>
                              </select>
                            </label>
                            <label class="field">
                              <span>生成日期</span>
                              <select
                                v-model.number="form.weeklyGenerateWeekday"
                                :disabled="!form.weeklyReportEnabled"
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
                            <label v-if="form.weeklyGenerateMode === 'auto'" class="field">
                              <span>生成时间</span>
                              <input
                                v-model="form.weeklyGenerateTime"
                                type="time"
                                :disabled="!form.weeklyReportEnabled"
                              />
                            </label>
                          </div>
                        </div>

                        <div class="report-output">
                          <label class="field">
                            <span>报告输出目录</span>
                            <input
                              v-model="form.outputDirectory"
                              type="text"
                              placeholder="例如：D:\\PulseBrief\\reports"
                              :disabled="!form.dailyReportEnabled && !form.weeklyReportEnabled"
                            />
                          </label>
                          <label class="field retention-field">
                            <span>保留天数</span>
                            <div class="input-unit">
                              <input v-model.number="form.retentionDays" type="number" min="0" />
                              <span>天</span>
                            </div>
                          </label>
                        </div>
                      </div>
                    </section>

                    <section class="settings-band ai-band">
                      <div class="band-heading">
                        <div>
                          <BaseIcon name="bot" :size="17" />
                          <h4>AI 配置</h4>
                        </div>
                      </div>

                      <div class="ai-grid">
                        <label class="field">
                          <span>配置 ID</span>
                          <input v-model="form.aiConfigId" type="text" />
                        </label>
                        <label class="field">
                          <span>服务提供商</span>
                          <select v-model="form.aiProvider">
                            <option value="openai">OpenAI</option>
                            <option value="deepseek">DeepSeek</option>
                            <option value="ollama">Ollama</option>
                          </select>
                        </label>
                        <label class="field model-field">
                          <span>模型</span>
                          <input v-model="form.aiModel" type="text" />
                        </label>
                        <label class="field">
                          <span>Temperature</span>
                          <input
                            v-model.number="form.temperature"
                            type="number"
                            min="0"
                            max="2"
                            step="0.1"
                          />
                        </label>
                        <label class="field">
                          <span>Max Tokens</span>
                          <input v-model.number="form.maxTokens" type="number" min="1" />
                        </label>
                      </div>
                    </section>
                  </div>
                </section>
              </main>

              <aside class="preview-panel motion-panel">
                <div class="preview-heading">
                  <div>
                    <h3>配置预览</h3>
                    <p>创建后将按以下规则运行</p>
                  </div>
                  <span class="live-indicator"><i /> 实时</span>
                </div>

                <div class="preview-list">
                  <div class="preview-item">
                    <span class="preview-icon amber">
                      <BaseIcon name="folder" :size="16" />
                    </span>
                    <div>
                      <span>监听路径</span>
                      <strong>{{ normalizedPaths.length || 0 }} 个路径</strong>
                      <small>{{ normalizedPaths[0] || "等待配置" }}</small>
                    </div>
                  </div>
                  <div class="preview-item">
                    <span class="preview-icon green">
                      <BaseIcon name="git" :size="16" />
                    </span>
                    <div>
                      <span>变化检测方式</span>
                      <strong>{{ detectionLabel }}</strong>
                      <small>{{ form.gitEnabled ? "Git 感知已开启" : "Git 感知未开启" }}</small>
                    </div>
                  </div>
                  <div class="preview-item">
                    <span class="preview-icon blue">
                      <BaseIcon name="clock" :size="16" />
                    </span>
                    <div>
                      <span>工作时间</span>
                      <strong>{{ scheduleSummary }}</strong>
                      <small>{{ form.timezone }}</small>
                    </div>
                  </div>
                  <div class="preview-item">
                    <span class="preview-icon coral">
                      <BaseIcon name="daily" :size="16" />
                    </span>
                    <div>
                      <span>日报设置</span>
                      <strong>{{ dailySummary }}</strong>
                    </div>
                  </div>
                  <div class="preview-item">
                    <span class="preview-icon rose">
                      <BaseIcon name="weekly" :size="16" />
                    </span>
                    <div>
                      <span>周报设置</span>
                      <strong>{{ weeklySummary }}</strong>
                    </div>
                  </div>
                  <div class="preview-item">
                    <span class="preview-icon violet">
                      <BaseIcon name="bot" :size="16" />
                    </span>
                    <div>
                      <span>AI 模型</span>
                      <strong>{{ form.aiModel || "未选择" }}</strong>
                      <small>{{ form.aiProvider || "未选择提供商" }}</small>
                    </div>
                  </div>
                </div>

                <div class="readiness-block">
                  <div class="readiness-title">
                    <div>
                      <h4>创建前检查</h4>
                      <span>{{ readinessPercent }}%</span>
                    </div>
                    <span class="progress-track compact">
                      <span :style="{ width: `${readinessPercent}%` }" />
                    </span>
                  </div>

                  <ul>
                    <li
                      v-for="item in readinessChecks"
                      :key="item.label"
                      :class="{ ready: item.ready }"
                    >
                      <span>
                        <BaseIcon :name="item.ready ? 'check' : 'more'" :size="13" />
                      </span>
                      {{ item.label }}
                    </li>
                  </ul>
                </div>
              </aside>
            </div>
          </div>

          <footer class="studio-footer">
            <div class="footer-note">
              <BaseIcon name="pulse" :size="16" />
              <span>工作空间创建后立即开始监听，可随时在设置中修改。</span>
            </div>
            <div class="footer-actions">
              <BaseButton variant="ghost" :disabled="submitting" @click="resetForm">
                重置
              </BaseButton>
              <BaseButton variant="secondary" :disabled="submitting" @click="closeModal">
                取消
              </BaseButton>
              <BaseButton type="submit" icon="plus" :loading="submitting">
                {{ submitText }}
              </BaseButton>
            </div>
          </footer>
        </form>
      </section>
    </div>
  </Teleport>
</template>

<style scoped>
.workspace-overlay {
  position: fixed;
  z-index: 1000;
  inset: 0;
  display: grid;
  padding: 14px;
  place-items: center;
  background: rgba(15, 23, 42, 0.38);
  backdrop-filter: blur(7px);
}

.workspace-studio {
  display: flex;
  width: min(1480px, 100%);
  height: min(920px, calc(100vh - 28px));
  min-height: 600px;
  flex-direction: column;
  overflow: hidden;
  font-family: Geist, "SF Pro Display", "PingFang SC", "Microsoft YaHei", sans-serif;
  background: #f7f9fc;
  border: 1px solid rgba(221, 228, 238, 0.96);
  border-radius: 8px;
  box-shadow: 0 32px 90px rgba(15, 23, 42, 0.24);
}

.studio-header {
  display: grid;
  min-height: 88px;
  flex: 0 0 auto;
  grid-template-columns: minmax(0, 1fr) 180px 34px;
  align-items: center;
  padding: 14px 20px;
  gap: 22px;
  background: rgba(255, 255, 255, 0.96);
  border-bottom: 1px solid #e4eaf2;
}

.title-group {
  display: flex;
  min-width: 0;
  align-items: center;
  gap: 14px;
}

.back-button,
.close-button,
.icon-action {
  display: grid;
  padding: 0;
  place-items: center;
  background: transparent;
  border: 0;
  cursor: pointer;
}

.back-button {
  width: 36px;
  height: 36px;
  color: #475467;
  background: #f5f7fa;
  border: 1px solid #e4e9f0;
  border-radius: 7px;
}

.back-button svg {
  transform: rotate(180deg);
}

.back-button:hover,
.close-button:hover {
  color: #155eef;
  background: #edf4ff;
}

.breadcrumb {
  display: flex;
  align-items: center;
  margin-bottom: 4px;
  gap: 7px;
  color: #98a2b3;
  font-size: 11px;
}

.breadcrumb strong {
  color: #667085;
  font-weight: 600;
}

.title-group h2 {
  margin: 0;
  color: #101828;
  font-size: clamp(22px, 2vw, 30px);
  font-weight: 760;
  letter-spacing: 0;
  line-height: 1.08;
}

.title-group p {
  margin: 5px 0 0;
  color: #667085;
  font-size: 12px;
}

.header-progress > div,
.readiness-title > div {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 7px;
  color: #667085;
  font-size: 10px;
}

.header-progress strong {
  color: #155eef;
  font-size: 12px;
}

.progress-track {
  display: block;
  width: 100%;
  height: 5px;
  overflow: hidden;
  background: #e9eef5;
  border-radius: 999px;
}

.progress-track > span {
  display: block;
  height: 100%;
  background: #246bfd;
  border-radius: inherit;
  transition: width 0.25s ease;
}

.close-button {
  width: 34px;
  height: 34px;
  color: #98a2b3;
  border-radius: 7px;
}

.studio-form {
  display: flex;
  min-height: 0;
  flex: 1;
  flex-direction: column;
}

.studio-scroll {
  min-height: 0;
  flex: 1;
  padding: 14px 16px 18px;
  overflow: auto;
}

.error-banner {
  display: flex;
  align-items: center;
  padding: 10px 12px;
  margin-bottom: 10px;
  gap: 9px;
  color: #b42318;
  font-size: 12px;
  background: #fff3f2;
  border: 1px solid #fecdca;
  border-radius: 7px;
}

.error-icon {
  display: grid;
  width: 20px;
  height: 20px;
  place-items: center;
  color: #ffffff;
  font-size: 11px;
  font-weight: 800;
  background: #f04438;
  border-radius: 50%;
}

.studio-grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 270px;
  align-items: start;
  gap: 12px;
}

.configuration-column {
  display: grid;
  min-width: 0;
  grid-auto-flow: dense;
  gap: 10px;
}

.config-panel,
.preview-panel {
  background: #ffffff;
  border: 1px solid #dfe6ef;
  border-radius: 8px;
  box-shadow: 0 3px 10px rgba(16, 24, 40, 0.025);
}

.config-panel {
  padding: 15px;
}

.panel-heading,
.preview-heading,
.band-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}

.panel-heading {
  margin-bottom: 14px;
}

.panel-heading > div,
.band-heading > div {
  display: flex;
  align-items: center;
  gap: 9px;
}

.panel-heading h3,
.preview-heading h3,
.panel-heading p,
.preview-heading p,
.band-heading h4 {
  margin: 0;
}

.panel-heading h3,
.preview-heading h3 {
  color: #182230;
  font-size: 13px;
  font-weight: 720;
}

.panel-heading p,
.preview-heading p {
  margin-top: 3px;
  color: #98a2b3;
  font-size: 10px;
}

.panel-icon,
.preview-icon {
  display: grid;
  flex: 0 0 auto;
  place-items: center;
  border-radius: 7px;
}

.panel-icon {
  width: 32px;
  height: 32px;
}

.panel-icon.blue,
.preview-icon.blue {
  color: #246bfd;
  background: #edf4ff;
}

.panel-icon.amber,
.preview-icon.amber {
  color: #f79009;
  background: #fff4e5;
}

.panel-icon.violet,
.preview-icon.violet {
  color: #7a5af8;
  background: #f2efff;
}

.preview-icon.green {
  color: #12b76a;
  background: #eafbf2;
}

.preview-icon.coral {
  color: #f97316;
  background: #fff1e8;
}

.preview-icon.rose {
  color: #f04468;
  background: #fff0f3;
}

.initial-status,
.live-indicator {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: #027a48;
  font-size: 10px;
  font-weight: 650;
}

.initial-status i,
.live-indicator i {
  width: 7px;
  height: 7px;
  background: #12b76a;
  border-radius: 50%;
  box-shadow: 0 0 0 3px rgba(18, 183, 106, 0.1);
}

.form-grid,
.columns-12 {
  display: grid;
  grid-auto-flow: dense;
  gap: 11px;
}

.columns-12 {
  grid-template-columns: repeat(12, minmax(0, 1fr));
}

.span-5 {
  grid-column: span 5;
}

.span-7 {
  grid-column: span 7;
}

.field {
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: 6px;
}

.field > span,
.field-label {
  color: #475467;
  font-size: 10.5px;
  font-weight: 650;
}

.field strong,
.field-label strong {
  color: #f04438;
}

.field small {
  color: #98a2b3;
  font-size: 9px;
}

.field input,
.field select,
.path-row input {
  width: 100%;
  height: 36px;
  min-width: 0;
  padding: 0 10px;
  color: #101828;
  font-size: 11px;
  background: #ffffff;
  border: 1px solid #d5dde8;
  border-radius: 6px;
  outline: none;
  transition: border-color 0.16s ease, box-shadow 0.16s ease;
}

.field input:focus,
.field select:focus,
.path-row input:focus {
  border-color: #246bfd;
  box-shadow: 0 0 0 3px rgba(36, 107, 253, 0.09);
}

.field input:disabled,
.field select:disabled {
  color: #98a2b3;
  background: #f7f9fc;
  cursor: not-allowed;
}

.watcher-layout {
  display: grid;
  grid-template-columns: minmax(0, 1.45fr) minmax(310px, 0.85fr);
  gap: 16px;
}

.path-list {
  display: grid;
  margin-top: 7px;
  gap: 6px;
}

.path-row {
  display: grid;
  grid-template-columns: 20px minmax(0, 1fr) 30px;
  align-items: center;
  gap: 5px;
}

.path-picker-shell {
  position: relative;
  min-width: 0;
}

.path-picker-shell .path-input {
  padding-right: 38px;
  cursor: pointer;
}

.path-browse-button {
  position: absolute;
  top: 3px;
  right: 3px;
  display: grid;
  width: 30px;
  height: 30px;
  padding: 0;
  place-items: center;
  color: #667085;
  background: #f7f9fc;
  border: 0;
  border-radius: 5px;
  cursor: pointer;
}

.path-browse-button:hover:not(:disabled) {
  color: #155eef;
  background: #edf4ff;
}

.path-kind-menu {
  position: absolute;
  z-index: 20;
  top: calc(100% + 6px);
  right: 0;
  display: grid;
  width: min(300px, 100%);
  padding: 5px;
  gap: 3px;
  background: #ffffff;
  border: 1px solid #dfe6ef;
  border-radius: 7px;
  box-shadow: 0 16px 36px rgba(16, 24, 40, 0.16);
}

.path-kind-menu > button {
  display: grid;
  width: 100%;
  grid-template-columns: 34px minmax(0, 1fr);
  align-items: center;
  padding: 8px;
  gap: 9px;
  text-align: left;
  background: transparent;
  border: 0;
  border-radius: 6px;
  cursor: pointer;
}

.path-kind-menu > button:hover:not(:disabled) {
  background: #f7f9fc;
}

.path-kind-icon {
  display: grid;
  width: 32px;
  height: 32px;
  place-items: center;
  border-radius: 6px;
}

.path-kind-icon.amber {
  color: #f79009;
  background: #fff4e5;
}

.path-kind-icon.blue {
  color: #246bfd;
  background: #edf4ff;
}

.path-kind-menu strong,
.path-kind-menu small {
  display: block;
}

.path-kind-menu strong {
  color: #344054;
  font-size: 10.5px;
}

.path-kind-menu small {
  margin-top: 2px;
  color: #98a2b3;
  font-size: 8.5px;
}

.drag-handle {
  color: #98a2b3;
  font-size: 12px;
  letter-spacing: 0;
  text-align: center;
}

.icon-action {
  width: 30px;
  height: 30px;
  color: #98a2b3;
  border-radius: 6px;
}

.icon-action.danger:hover {
  color: #d92d20;
  background: #fff0ee;
}

.add-path {
  display: inline-flex;
  height: 30px;
  align-items: center;
  padding: 0 9px;
  margin: 7px 0 11px 25px;
  gap: 5px;
  color: #155eef;
  font-size: 10px;
  font-weight: 650;
  background: #edf4ff;
  border: 0;
  border-radius: 6px;
  cursor: pointer;
}

.filter-grid,
.compact-grid,
.ai-grid {
  display: grid;
  grid-auto-flow: dense;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.scan-area {
  padding-left: 16px;
  border-left: 1px solid #edf0f4;
}

.input-unit {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
}

.input-unit input {
  border-radius: 6px 0 0 6px;
}

.input-unit > span {
  display: grid;
  min-width: 47px;
  height: 36px;
  padding: 0 8px;
  place-items: center;
  color: #667085;
  font-size: 9.5px;
  background: #f7f9fc;
  border: 1px solid #d5dde8;
  border-left: 0;
  border-radius: 0 6px 6px 0;
}

.field-block {
  margin-top: 12px;
}

.segment-control {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  padding: 3px;
  margin-top: 7px;
  background: #f2f4f7;
  border-radius: 7px;
}

.segment-control button {
  min-width: 0;
  height: 30px;
  padding: 0 5px;
  overflow: hidden;
  color: #667085;
  font-size: 9.5px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
  background: transparent;
  border: 1px solid transparent;
  border-radius: 5px;
  cursor: pointer;
}

.segment-control button.active {
  color: #155eef;
  background: #ffffff;
  border-color: #b2ccff;
  box-shadow: 0 2px 5px rgba(16, 24, 40, 0.06);
}

.toggle-list {
  margin-top: 10px;
  border-top: 1px solid #edf0f4;
}

.toggle-row,
.inline-switch,
.report-title {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  cursor: pointer;
}

.toggle-row {
  padding: 9px 0;
}

.toggle-row + .toggle-row {
  border-top: 1px solid #f0f2f5;
}

.toggle-row > span,
.report-title > span {
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: 2px;
}

.toggle-row strong,
.report-title strong {
  color: #344054;
  font-size: 10px;
  font-weight: 650;
}

.toggle-row small,
.report-title small {
  color: #98a2b3;
  font-size: 8.5px;
}

.toggle-row input,
.inline-switch input,
.report-title input {
  position: absolute;
  width: 1px;
  height: 1px;
  opacity: 0;
}

.switch-control {
  position: relative;
  width: 30px;
  height: 17px;
  flex: 0 0 30px;
  background: #d0d5dd;
  border-radius: 999px;
  transition: background-color 0.18s ease;
}

.switch-control::after {
  position: absolute;
  top: 2px;
  left: 2px;
  width: 13px;
  height: 13px;
  content: "";
  background: #ffffff;
  border-radius: 50%;
  box-shadow: 0 1px 3px rgba(16, 24, 40, 0.24);
  transition: transform 0.18s ease;
}

input:checked + .switch-control {
  background: #246bfd;
}

input:checked + .switch-control::after {
  transform: translateX(13px);
}

input:disabled + .switch-control {
  cursor: not-allowed;
  opacity: 0.45;
}

.advanced-shell {
  padding: 0;
  overflow: hidden;
}

.advanced-heading {
  display: flex;
  width: 100%;
  align-items: center;
  justify-content: space-between;
  padding: 13px 15px;
  color: #475467;
  background: #ffffff;
  border: 0;
  cursor: pointer;
}

.advanced-heading > span:first-child {
  display: flex;
  align-items: center;
  gap: 9px;
  text-align: left;
}

.advanced-heading strong,
.advanced-heading small {
  display: block;
}

.advanced-heading strong {
  color: #182230;
  font-size: 13px;
}

.advanced-heading small {
  margin-top: 3px;
  color: #98a2b3;
  font-size: 10px;
}

.advanced-heading > svg {
  transition: transform 0.2s ease;
}

.advanced-heading > svg.rotated {
  transform: rotate(180deg);
}

.advanced-content {
  display: grid;
  padding: 0 15px 15px;
  overflow: hidden;
  gap: 10px;
}

.settings-band {
  padding-top: 12px;
  border-top: 1px solid #edf0f4;
}

.band-heading {
  margin-bottom: 10px;
}

.band-heading h4 {
  color: #344054;
  font-size: 11px;
}

.band-heading svg {
  color: #667085;
}

.inline-switch {
  color: #667085;
  font-size: 9.5px;
}

.schedule-grid {
  display: grid;
  grid-auto-flow: dense;
  grid-template-columns: 160px minmax(280px, 1fr) 125px 125px 180px;
  align-items: end;
  gap: 9px;
  transition: opacity 0.18s ease;
}

.schedule-grid.disabled,
.report-column > div.disabled {
  opacity: 0.58;
}

.weekday-field {
  min-width: 0;
}

.weekday-list {
  display: grid;
  grid-template-columns: repeat(7, minmax(30px, 1fr));
  margin-top: 6px;
  gap: 4px;
}

.weekday-option {
  display: grid;
  height: 36px;
  place-items: center;
  color: #667085;
  font-size: 10px;
  font-weight: 650;
  background: #ffffff;
  border: 1px solid #d5dde8;
  border-radius: 6px;
  cursor: pointer;
}

.weekday-option input {
  position: absolute;
  opacity: 0;
}

.weekday-option.selected {
  color: #155eef;
  background: #edf4ff;
  border-color: #84adff;
}

.weekday-option:has(input:disabled) {
  cursor: not-allowed;
  opacity: 0.55;
}

.pause-switch {
  height: 36px;
  padding: 0 9px;
  background: #f8fafc;
  border: 1px solid #e4eaf2;
  border-radius: 6px;
}

.report-grid {
  display: grid;
  grid-auto-flow: dense;
  grid-template-columns: minmax(220px, 1fr) minmax(220px, 1fr) minmax(270px, 1.2fr);
  gap: 0;
  border: 1px solid #e4eaf2;
  border-radius: 7px;
}

.report-column,
.report-output {
  padding: 11px;
}

.report-column + .report-column,
.report-output {
  border-left: 1px solid #e4eaf2;
}

.report-title {
  margin-bottom: 9px;
}

.report-column > div {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 7px;
}

.report-output {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 88px;
  align-items: end;
  gap: 7px;
  background: #fbfcfe;
}

.ai-grid {
  grid-template-columns: 1fr 1fr 1.2fr 0.6fr 0.7fr;
}

.preview-panel {
  position: sticky;
  top: 0;
  padding: 15px;
}

.preview-heading {
  padding-bottom: 13px;
  border-bottom: 1px solid #edf0f4;
}

.preview-list {
  padding: 5px 0;
}

.preview-item {
  display: grid;
  min-width: 0;
  grid-template-columns: 32px minmax(0, 1fr);
  align-items: start;
  padding: 9px 0;
  gap: 9px;
}

.preview-icon {
  width: 30px;
  height: 30px;
}

.preview-item > div {
  min-width: 0;
}

.preview-item span,
.preview-item strong,
.preview-item small {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.preview-item > div > span {
  margin-bottom: 2px;
  color: #98a2b3;
  font-size: 9px;
}

.preview-item strong {
  color: #344054;
  font-size: 10.5px;
  font-weight: 650;
}

.preview-item small {
  margin-top: 3px;
  color: #667085;
  font-size: 9px;
}

.readiness-block {
  padding-top: 14px;
  border-top: 1px solid #edf0f4;
}

.readiness-title h4,
.readiness-title span {
  margin: 0;
  color: #344054;
  font-size: 11px;
  font-weight: 700;
}

.readiness-title > div > span {
  color: #155eef;
}

.progress-track.compact {
  height: 4px;
}

.readiness-block ul {
  display: grid;
  padding: 0;
  margin: 13px 0 0;
  gap: 8px;
  list-style: none;
}

.readiness-block li {
  display: flex;
  align-items: center;
  gap: 7px;
  color: #98a2b3;
  font-size: 9.5px;
}

.readiness-block li > span {
  display: grid;
  width: 18px;
  height: 18px;
  flex: 0 0 18px;
  place-items: center;
  background: #f2f4f7;
  border-radius: 50%;
}

.readiness-block li.ready {
  color: #344054;
}

.readiness-block li.ready > span {
  color: #039855;
  background: #eafbf2;
}

.studio-footer {
  display: flex;
  min-height: 62px;
  flex: 0 0 auto;
  align-items: center;
  justify-content: space-between;
  padding: 9px 18px;
  gap: 16px;
  background: #ffffff;
  border-top: 1px solid #e4eaf2;
  box-shadow: 0 -8px 22px rgba(16, 24, 40, 0.035);
}

.footer-note,
.footer-actions {
  display: flex;
  align-items: center;
}

.footer-note {
  gap: 7px;
  color: #667085;
  font-size: 10px;
}

.footer-note svg {
  color: #12b76a;
}

.footer-actions {
  gap: 8px;
}

@media (max-width: 1180px) {
  .studio-grid {
    grid-template-columns: minmax(0, 1fr) 238px;
  }

  .watcher-layout {
    grid-template-columns: minmax(0, 1.2fr) minmax(270px, 0.8fr);
  }

  .schedule-grid {
    grid-template-columns: 150px minmax(260px, 1fr) 115px 115px;
  }

  .pause-switch {
    grid-column: 1 / -1;
  }

  .report-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .report-output {
    grid-column: 1 / -1;
    border-top: 1px solid #e4eaf2;
    border-left: 0;
  }
}

@media (max-width: 920px) {
  .workspace-overlay {
    padding: 0;
  }

  .workspace-studio {
    width: 100%;
    height: 100vh;
    min-height: 0;
    border: 0;
    border-radius: 0;
  }

  .studio-header {
    grid-template-columns: minmax(0, 1fr) 34px;
  }

  .header-progress {
    display: none;
  }

  .studio-grid,
  .watcher-layout {
    grid-template-columns: minmax(0, 1fr);
  }

  .scan-area {
    padding: 14px 0 0;
    border-top: 1px solid #edf0f4;
    border-left: 0;
  }

  .preview-panel {
    position: static;
  }

  .preview-list {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    column-gap: 18px;
  }
}

@media (max-width: 680px) {
  .studio-header {
    min-height: 78px;
    padding: 11px 12px;
    gap: 8px;
  }

  .title-group {
    gap: 9px;
  }

  .title-group h2 {
    font-size: 20px;
  }

  .title-group p,
  .breadcrumb,
  .footer-note {
    display: none;
  }

  .studio-scroll {
    padding: 9px;
  }

  .config-panel {
    padding: 12px;
  }

  .columns-12,
  .filter-grid,
  .compact-grid,
  .schedule-grid,
  .report-grid,
  .ai-grid,
  .preview-list {
    grid-template-columns: minmax(0, 1fr);
  }

  .span-5,
  .span-7,
  .report-output {
    grid-column: auto;
  }

  .report-column + .report-column,
  .report-output {
    border-top: 1px solid #e4eaf2;
    border-left: 0;
  }

  .report-output {
    grid-template-columns: minmax(0, 1fr) 92px;
  }

  .weekday-list {
    grid-template-columns: repeat(7, minmax(28px, 1fr));
  }

  .studio-footer {
    justify-content: flex-end;
    padding: 8px 10px;
  }

  .footer-actions {
    width: 100%;
  }

  .footer-actions > :first-child {
    display: none;
  }

  .footer-actions > * {
    flex: 1;
  }
}
</style>
