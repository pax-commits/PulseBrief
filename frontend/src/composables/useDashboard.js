import { computed, ref } from "vue";
import { createDashboardMock } from "../mocks/dashboard";

function delay(milliseconds) {
  return new Promise((resolve) => {
    window.setTimeout(resolve, milliseconds);
  });
}

export function useDashboard() {
  const mock = createDashboardMock();

  const activeNav = ref("dashboard");
  const currentWorkspaceId = ref("mcs");
  const searchKeyword = ref("");
  const scanning = ref(false);
  const generating = ref(false);
  const generatedAt = ref("18:10");

  const navGroups = ref(mock.navGroups);
  const workspaces = ref(mock.workspaces);
  const stats = ref(mock.stats);
  const columns = ref(mock.columns);
  const dailyPreview = ref(mock.dailyPreview);
  const overviewItems = ref(mock.overviewItems);
  const tags = ref(mock.tags);

  const currentWorkspace = computed(() => {
    return workspaces.value.find((workspace) => {
      return workspace.id === currentWorkspaceId.value;
    }) || workspaces.value[0];
  });

  const statusItems = computed(() => {
    return [
      {
        key: "listener",
        icon: "pulse",
        label: "监听状态",
        value: "监听中",
        indicator: "running",
      },
      {
        key: "interval",
        icon: "clock",
        label: "扫描间隔",
        value: "5 分钟",
      },
      {
        key: "schedule",
        icon: "clock",
        label: "工作时间",
        value: "09:00 – 18:00",
      },
      {
        key: "branch",
        icon: "branch",
        label: "Git 分支",
        value: "feature/report-ai",
        primary: true,
      },
    ];
  });

  const filteredColumns = computed(() => {
    const keyword = searchKeyword.value.trim().toLowerCase();

    if (!keyword) {
      return columns.value;
    }

    return columns.value.map((column) => {
      return {
        ...column,
        cards: column.cards.filter((card) => {
          const searchable = [
            card.title,
            card.description,
            card.file,
            card.branch,
            card.extension,
          ]
            .join(" ")
            .toLowerCase();

          return searchable.includes(keyword);
        }),
      };
    });
  });

  const totalVisibleCards = computed(() => {
    return filteredColumns.value.reduce((total, column) => {
      return total + column.cards.length;
    }, 0);
  });

  async function runScan() {
    if (scanning.value) {
      return;
    }

    scanning.value = true;
    await delay(900);

    const scanStat = stats.value.find((item) => item.key === "scan");
    if (scanStat) {
      scanStat.value = String(Number(scanStat.value) + 1);
      scanStat.compare = "刚刚完成一次扫描";
    }

    scanning.value = false;
  }

  async function generateDailyReport() {
    if (generating.value) {
      return;
    }

    generating.value = true;
    await delay(1100);

    const now = new Date();
    generatedAt.value = [
      String(now.getHours()).padStart(2, "0"),
      String(now.getMinutes()).padStart(2, "0"),
    ].join(":");

    const reportStat = stats.value.find((item) => item.key === "report");
    if (reportStat) {
      reportStat.value = "已生成";
      reportStat.compare = `${generatedAt.value} 手动生成`;
    }

    generating.value = false;
  }

  function addMockCard(columnId) {
    const target = columns.value.find((column) => column.id === columnId);

    if (!target) {
      return;
    }

    target.cards.push({
      id: Date.now(),
      title: "新的模拟工作项",
      description: "这是临时添加的 Mock 数据，可替换为后端返回的阶段总结。",
      file: "mock_task.vue",
      extension: ".vue",
      branch: "feature/mock-data",
      time: "刚刚",
      ownerName: "彭帅毅",
      avatar: "PS",
      avatarTone: "violet",
    });
  }

  function appendWorkspace(workspace) {
    const id = workspace?.id || `workspace-${Date.now()}`;
    const existing = workspaces.value.some((item) => item.id === id);

    if (!existing) {
      const colors = [
        "#246bfd",
        "#12b76a",
        "#7a5af8",
        "#f79009",
        "#ee46bc",
      ];

      workspaces.value.push({
        id,
        name: workspace?.name || "未命名工作空间",
        status: workspace?.status || "running",
        color: colors[workspaces.value.length % colors.length],
      });
    }

    currentWorkspaceId.value = id;
  }

  function selectTag(tag) {
    searchKeyword.value = tag.label;
  }

  return {
    activeNav,
    currentWorkspaceId,
    searchKeyword,
    scanning,
    generating,
    generatedAt,
    navGroups,
    workspaces,
    stats,
    dailyPreview,
    overviewItems,
    tags,
    currentWorkspace,
    statusItems,
    filteredColumns,
    totalVisibleCards,
    runScan,
    generateDailyReport,
    addMockCard,
    appendWorkspace,
    selectTag,
  };
}
