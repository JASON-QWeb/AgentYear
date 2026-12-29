export type Preference = "system" | "zh" | "en";
export function preference(value: unknown): Preference {
  return value === "zh" || value === "en" ? value : "system";
}
export function resolveLanguage(choice: Preference, system: string) {
  if (choice !== "system") return choice;
  return /^zh(?:[-_]|$)/i.test(system) ? "zh" : "en";
}

export let language: "zh" | "en" = "zh";
export function useLanguageForText(value: "zh" | "en") {
  language = value;
}
export const tr = (zh: string, en: string) => (language === "zh" ? zh : en);
export const units = (n: number, zh: string, en: string) =>
  n.toLocaleString(language) + " " + tr(zh, en + (n === 1 ? "" : "s"));

const messages: Record<string, string> = {
  时间或用量异常: "Invalid time or usage",
  已达本次读取上限: "Record limit reached",
  "CSV 行过长": "CSV row too long",
  "CSV 无效行": "Invalid CSV row",
  "CSV 行数超限": "CSV row limit reached",
  数据库无法打开: "Could not open a database",
  数据库无法读取: "Could not read a database",
  部分数据表不可读: "Some tables could not be read",
  数据库读取中断: "Database read interrupted",
  旧版会话库: "Older session database",
  会话记录异常: "Invalid session record",
  会话数据表无法读取: "Could not read the session table",
  "Grok Build 消息缺少时间": "Grok Build message missing a timestamp",
  "Grok Build CSV 无效行": "Invalid Grok Build CSV row",
  "Grok Build CSV 用量或时间异常": "Invalid Grok Build usage or timestamp",
  "请检查电脑名称后再保存。": "Check the computer names and try again.",
  "电脑名称未能保存，请检查写入权限后重试。":
    "Could not save names. Check write permissions and try again.",
  "已为原有记录补充电脑名称。": "Added computer names to existing records.",
  "没有新增记录，已保留原有数据。": "No new records. Your existing data is unchanged.",
  "合并完成，重复记录只统计一次。": "Merged. Duplicate records count only once.",
  所选文件无法读取: "Could not read the selected file",
  "CSV 超过 256 MB": "CSV exceeds 256 MB",
  "CSV 无法打开": "Could not open CSV",
  "CSV 格式不符或文件不完整": "Unsupported or incomplete CSV",
  "读取中断，可以重新扫描或导入其他文件。": "Scan interrupted. Rescan or import other files.",
  "已停止扫描，保留上次结果。": "Scan stopped. Previous results kept.",
  "已取消导入。": "Import canceled.",
  "已取消本次导入。": "Import canceled.",
  "已移除导入数据。": "Imported data removed.",
  "未能保存 CSV，请选择其他位置。": "Could not save CSV. Try another location.",
  文件过大或无法访问: "File too large or inaccessible",
  文件无法读取: "Unreadable file",
  对话文件不完整: "Incomplete conversation file",
  编辑器历史行不完整: "Incomplete editor history row",
  编辑器消息缺少时间: "Editor message missing a timestamp",
  目录扫描达到上限: "Folder scan limit reached",
  日志目录不可访问: "Log folder inaccessible",
  部分路径不可访问: "Some paths were inaccessible",
  "旧版 Antigravity 文件仅有二进制记录": "Older Antigravity history is binary only",
  部分会话未能解析: "Some sessions could not be parsed",
  扫描已提前结束: "Scan ended early",
  日志无法读取: "Unreadable log",
  压缩日志无法读取: "Unreadable compressed log",
  已跳过超长行: "Skipped an oversized line",
  不完整的日志行: "Incomplete log line",
  部分日志读取中断: "Log read interrupted",
  "不完整的 Codex 记录": "Incomplete Codex record",
  "操作未完成，请检查文件名和访问权限。": "Check the file name and permissions and try again.",
  "部分会话无法整理，请重新扫描或导入 CSV。":
    "Some sessions could not be processed. Rescan or import a CSV.",
  本地工作台: "Local workspace",
  "Grok Build 用量表": "Grok Build usage CSV",
  "VS Code 对话": "VS Code Chat",
};
export function translateMessage(text: string) {
  if (language === "zh") return text;
  const exported = text.match(/^已导出全部年份，共 (\d+) 条记录。$/);
  if (exported) return "Exported all years · " + units(Number(exported[1]), "条记录", "record");
  return messages[text] ?? text;
}
