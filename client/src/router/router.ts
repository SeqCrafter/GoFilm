import {
    createRouter,
    createWebHistory,
    type RouteRecordRaw,
} from "vue-router";

import Home from "../views/Home.vue";
const Detail = () => import("../views/Detail.vue");
const Play = () => import("../views/Play.vue");
const Browse = () => import("../views/Browse.vue");
const Search = () => import("../views/Search.vue");
const Rank = () => import("../views/Rank.vue");
const Topic = () => import("../views/Topic.vue");
const TopicDetail = () => import("../views/TopicDetail.vue");
const Login = () => import("../views/Login.vue");
const AdminLogin = () => import("../views/manage/AdminLogin.vue");
const NotFound = () => import("../views/NotFound.vue");
const UserMedia = () => import("../views/UserMedia.vue");
const UserCenter = () => import("../views/user/UserCenter.vue");
const UserProfile = () => import("../views/user/Profile.vue");
const UserSecurity = () => import("../views/user/Security.vue");

// 管理后台: 按需加载, 前台访问时不下载后台代码
const ManageHome = () => import("../views/manage/ManageHome.vue");
const ManageIndex = () => import("../views/manage/Index.vue");
const Roadmap = () => import("../views/manage/Roadmap.vue");
const CollectManage = () => import("../views/manage/collect/CollectManage.vue");
const FailureRecord = () => import("../views/manage/collect/FailureRecord.vue");
const CronManage = () => import("../views/manage/cron/CronManage.vue");
const Film = () => import("../views/manage/film/Film.vue");
const FilmAdd = () => import("../views/manage/film/FilmAdd.vue");
const FilmClass = () => import("../views/manage/film/FilmClass.vue");
const FileUpload = () => import("../views/manage/file/FileUpload.vue");
const SiteConfig = () => import("../views/manage/system/SiteConfig.vue");
const Banners = () => import("../views/manage/system/Banners.vue");
const TopicManage = () => import("../views/manage/system/TopicManage.vue");
const UserManage = () => import("../views/manage/user/UserManage.vue");
const CommentManage = () => import("../views/manage/comment/CommentManage.vue");
const ToolHits = () => import("../views/manage/tool/ToolHits.vue");
import { getToken, isAdmin } from "../utils/token";
import { setPageTitle } from "../utils/pageTitle";

// 管理后台独立地址, 与前台用户登录/注册分开
export const ADMIN_BASE = "/admin";

const routes: RouteRecordRaw[] = [
    { path: "/", redirect: "/index" },
    { path: "/index", component: Home, meta: { title: "首页" } },
    { path: "/vod/detail", component: Detail, meta: { title: "影片详情" } },
    { path: "/vod/play", component: Play, meta: { title: "在线播放" } },
    { path: "/vod/type/:pid", component: Browse, meta: { title: "片库" } },
    { path: "/search", component: Search, meta: { title: "搜索" } },
    { path: "/rank", component: Rank, meta: { title: "热度排行榜" } },
    { path: "/topic", component: Topic, meta: { title: "专题合集" } },
    { path: "/topic/:id", component: TopicDetail, meta: { title: "专题详情" } },
    // 个人中心: 左侧导航统一收纳资料、安全、收藏与观看记录
    {
        path: "/me",
        component: UserCenter,
        meta: { title: "个人中心", requiresAuth: true },
        children: [
            { path: "", component: UserProfile, meta: { title: "个人资料" } },
            { path: "security", component: UserSecurity, meta: { title: "账号安全" } },
            { path: "favorites", component: UserMedia, meta: { title: "我的收藏" } },
            { path: "history", component: UserMedia, meta: { title: "观看记录" } },
        ]
    },
    // 兼容旧地址
    { path: "/filmDetail", redirect: (to: any) => ({ path: "/vod/detail", query: to.query }) },
    { path: "/filmClassify", redirect: (to: any) => ({ path: `/vod/type/${to.query.Pid ?? 1}`, query: to.query }) },
    { path: "/filmClassifySearch", redirect: (to: any) => ({ path: `/vod/type/${to.query.Pid ?? 1}`, query: to.query }) },
    // 前台用户登录 / 注册
    { path: "/login", component: Login, meta: { title: "登录", bare: true } },
    { path: "/register", component: Login, meta: { title: "注册", bare: true } },
    // 管理后台
    { path: `${ADMIN_BASE}/login`, component: AdminLogin, meta: { title: "管理后台登录", bare: true } },
    { path: "/manage/:rest(.*)*", redirect: (to: any) => ({ path: `${ADMIN_BASE}/${[].concat(to.params.rest || []).join("/")}`, query: to.query }) },
    {
        path: ADMIN_BASE,
        component: ManageHome,
        redirect: `${ADMIN_BASE}/index`,
        meta: { admin: true },
        children: [
            { path: "index", component: ManageIndex, meta: { title: "后台概览" } },
            { path: "plan", component: Roadmap, meta: { title: "开发计划" } },
            { path: "collect/index", component: CollectManage, meta: { title: "影视采集" } },
            { path: "collect/record", component: FailureRecord, meta: { title: "失效记录" } },
            { path: "system/webSite", component: SiteConfig, meta: { title: "站点配置" } },
            { path: "system/banners", component: Banners, meta: { title: "海报管理" } },
            { path: "system/topic", component: TopicManage, meta: { title: "专题管理" } },
            { path: "user", component: UserManage, meta: { title: "用户管理" } },
            { path: "comments", component: CommentManage, meta: { title: "评论管理" } },
            { path: "tool/hits", component: ToolHits, meta: { title: "批量热度" } },
            { path: "cron/index", component: CronManage, meta: { title: "定时任务" } },
            { path: "file/upload", component: FileUpload, meta: { title: "文件管理" } },
            { path: "film", component: Film, meta: { title: "影视信息" } },
            { path: "film/class", component: FilmClass, meta: { title: "影视分类" } },
            { path: "film/add", component: FilmAdd, meta: { title: "添加影片" } },
            { path: "film/edit/:mid", component: FilmAdd, meta: { title: "编辑影片" } },
            { path: "film/detail", component: ManageIndex, meta: { title: "后台概览" } },
            { path: "file/gallery", component: FileUpload, meta: { title: "文件管理" } },
        ]
    },
    { path: `/:pathMatch(.*)*`, component: NotFound, meta: { title: "页面未找到" } },
];

const router = createRouter({
    history: createWebHistory(),
    routes,
    scrollBehavior: (to, from, saved) => {
        if (saved) return saved
        // 同一页面只改筛选参数时不回到顶部
        if (to.path === from.path) return false
        return { top: 0 }
    }
});

// 管理后台只允许管理员访问, 未登录或普通用户跳到后台登录页
router.beforeEach((to) => {
    if (to.matched.some((r) => r.meta?.requiresAuth) && !getToken()) {
        return { path: "/login", query: { redirect: to.fullPath } }
    }
    if (to.matched.some((r) => r.meta?.admin) && !isAdmin()) {
        return { path: `${ADMIN_BASE}/login`, query: { redirect: to.fullPath } }
    }
    // 已登录用户再访问前台登录/注册页时回到首页
    if ((to.path === "/login" || to.path === "/register") && getToken()) {
        return { path: String(to.query.redirect || "/") }
    }
});

router.afterEach((to, from, failure) => {
    if (failure) return;
    if (to.path === "/search") {
        const keyword = String(to.query.search ?? "").trim();
        setPageTitle(keyword ? `搜索「${keyword}」` : "搜索");
    } else if (to.path !== from.path || String(to.query.id ?? "") !== String(from.query.id ?? "")) {
        setPageTitle(String(to.meta.title ?? ""));
    }
});

export { router }
