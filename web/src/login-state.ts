import { t } from "./i18n.ts";

export type LoginState = "signed-in" | "signed-out" | "";
export type Bootstrap = { authenticated: boolean; reason?: string };

// This non-secret marker helps explain a missing cookie. It never authenticates
// a browser and never stores a token, QR code, or native conversation content.
export function loginNotice(reason: string | undefined, previous: LoginState) {
  if (reason === "expired") return {
    title: t("需要重新登录"),
    message: t("旧版登录已到期，请重新登录一次。新版不会再按 30 天退出。"),
  };
  if (reason === "invalid") return {
    title: t("登录已失效"),
    message: t("这次登录已失效，可能已在其他设备上撤销。请重新登录，继续原来的会话。"),
  };
  if (previous === "signed-out") return {
    title: t("已退出登录"),
    message: t("你已退出当前浏览器。重新登录后可以继续原来的会话。"),
  };
  if (previous === "signed-in") return {
    title: t("需要重新登录"),
    message: t("此浏览器的登录信息已丢失，请重新登录。已有会话和正在进行的工作仍会保留。"),
  };
  return {
    title: t("登录你的工作空间"),
    message: t("当前浏览器尚未登录。请使用登录二维码或一次性链接进入工作空间。"),
  };
}
