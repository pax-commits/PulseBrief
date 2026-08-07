import {
    Create,
    Update,
    Delete,
    GetByID,
    List,
    ListPage,
    SelectWatchPath,
    Enable,
    Disable,
} from "../../wailsjs/go/wailsapi/WorkspaceAPI";

/**
 * 默认分页参数。
 */
const DEFAULT_PAGE = 1;
const DEFAULT_PAGE_SIZE = 10;

/**
 * 创建工作空间。
 *
 * @param {Object} data
 * @returns {Promise<Object>}
 */
export async function createWorkspace(data) {
    if (!data) {
        throw new Error("创建工作空间参数不能为空");
    }

    return Create(data);
}

/**
 * 更新工作空间。
 *
 * @param {Object} data
 * @returns {Promise<Object>}
 */
export async function updateWorkspace(data) {
    if (!data) {
        throw new Error("更新工作空间参数不能为空");
    }

    if (!data.id) {
        throw new Error("工作空间 ID 不能为空");
    }

    return Update(data);
}

/**
 * 删除工作空间。
 *
 * @param {string} id
 * @returns {Promise<void>}
 */
export async function deleteWorkspace(id) {
    id = normalizeID(id);

    return Delete(id);
}

/**
 * 根据 ID 查询工作空间详情。
 *
 * @param {string} id
 * @returns {Promise<Object>}
 */
export async function getWorkspaceByID(id) {
    id = normalizeID(id);

    return GetByID(id);
}

/**
 * 查询全部工作空间。
 *
 * 适用于：
 * - 左侧工作空间切换器
 * - 下拉选择器
 * - 工作空间数量较少的场景
 *
 * @returns {Promise<Array>}
 */
export async function listWorkspaces() {
    const result = await List();

    return Array.isArray(result) ? result : [];
}

/**
 * 分页查询工作空间。
 *
 * @param {Object} params
 * @param {number} params.page
 * @param {number} params.pageSize
 * @param {string} params.keyword
 * @param {string} params.status
 * @returns {Promise<Object>}
 */
export async function listWorkspacePage(params = {}) {
    const request = {
        page: normalizePositiveInteger(params.page, DEFAULT_PAGE),
        pageSize: normalizePositiveInteger(params.pageSize, DEFAULT_PAGE_SIZE),
        keyword: normalizeString(params.keyword),
        status: normalizeString(params.status),
    };

    const result = await ListPage(request);

    return normalizePageResult(result, request);
}

/**
 * 打开系统原生选择对话框。
 *
 * @param {"directory"|"file"} pathType
 * @returns {Promise<string>}
 */
export async function selectWorkspaceWatchPath(pathType = "directory") {
    if (!["directory", "file"].includes(pathType)) {
        throw new Error("不支持的监听路径类型");
    }

    return SelectWatchPath(pathType);
}

/**
 * 启用工作空间。
 *
 * @param {string} id
 * @returns {Promise<Object>}
 */
export async function enableWorkspace(id) {
    id = normalizeID(id);

    return Enable(id);
}

/**
 * 禁用工作空间。
 *
 * @param {string} id
 * @returns {Promise<Object>}
 */
export async function disableWorkspace(id) {
    id = normalizeID(id);

    return Disable(id);
}

/**
 * 标准化工作空间 ID。
 *
 * @param {string} id
 * @returns {string}
 */
function normalizeID(id) {
    const value = normalizeString(id);

    if (!value) {
        throw new Error("工作空间 ID 不能为空");
    }

    return value;
}

/**
 * 标准化字符串。
 *
 * @param {*} value
 * @returns {string}
 */
function normalizeString(value) {
    if (value == null) {
        return "";
    }

    return String(value).trim();
}

/**
 * 标准化正整数。
 *
 * @param {*} value
 * @param {number} defaultValue
 * @returns {number}
 */
function normalizePositiveInteger(value, defaultValue) {
    const number = Number(value);

    if (!Number.isInteger(number) || number <= 0) {
        return defaultValue;
    }

    return number;
}

/**
 * 标准化分页响应。
 *
 * 即使后端返回 null，也保证前端得到稳定的数据结构。
 *
 * @param {Object|null|undefined} result
 * @param {Object} request
 * @returns {Object}
 */
function normalizePageResult(result, request) {
    return {
        items: Array.isArray(result?.items) ? result.items : [],
        total: Number(result?.total ?? 0),
        page: Number(result?.page ?? request.page),
        pageSize: Number(result?.pageSize ?? request.pageSize),
        totalPages: Number(result?.totalPages ?? 0),
        hasPrevious: Boolean(result?.hasPrevious),
        hasNext: Boolean(result?.hasNext),
    };
}
