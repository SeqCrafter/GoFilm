import {
    createRouter,
    createWebHistory,
} from "vue-router";

import Home from "../views/Home.vue";
import Detail from "../views/Detail.vue";
import Play from "../views/Play.vue";
import Browse from "../views/Browse.vue";
import Search from "../views/Search.vue";
import Rank from "../views/Rank.vue";
import Topic from "../views/Topic.vue";
import TopicDetail from "../views/TopicDetail.vue";
import Login from "../views/Login.vue";
import AdminLogin from "../views/manage/AdminLogin.vue";
import NotFound from "../views/NotFound.vue";
import UserMedia from "../views/UserMedia.vue";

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
import { getToken, isAdmin } from "../utils/token";

// 管理后台独立地址, 与前台用户登录/注册分开
export const ADMIN_BASE = "/admin";

const routes = [
    { path: "/", redirect: "/index" },
    { path: "/index", component: Home },
    { path: "/vod/detail", component: Detail },
    { path: "/vod/play", component: Play },
    { path: "/vod/type/:pid", component: Browse },
    { path: "/search", component: Search },
    { path: "/rank", component: Rank },
    { path: "/topic", component: Topic },
    { path: "/topic/:id", component: TopicDetail },
    { path: "/me/history", component: UserMedia, meta: { requiresAuth: true } },
    { path: "/me/favorites", component: UserMedia, meta: { requiresAuth: true } },
    // 兼容旧地址
    { path: "/filmDetail", redirect: (to: any) => ({ path: "/vod/detail", query: to.query }) },
    { path: "/filmClassify", redirect: (to: any) => ({ path: `/vod/type/${to.query.Pid ?? 1}`, query: to.query }) },
    { path: "/filmClassifySearch", redirect: (to: any) => ({ path: `/vod/type/${to.query.Pid ?? 1}`, query: to.query }) },
    // 前台用户登录 / 注册
    { path: "/login", component: Login, meta: { bare: true } },
    { path: "/register", component: Login, meta: { bare: true } },
    // 管理后台
    { path: `${ADMIN_BASE}/login`, component: AdminLogin, meta: { bare: true } },
    { path: "/manage/:rest(.*)*", redirect: (to: any) => ({ path: `${ADMIN_BASE}/${[].concat(to.params.rest || []).join("/")}`, query: to.query }) },
    {
        path: ADMIN_BASE,
        component: ManageHome,
        redirect: `${ADMIN_BASE}/index`,
        meta: { admin: true },
        children: [
            { path: "index", component: ManageIndex },
            { path: "plan", component: Roadmap },
            { path: "collect/index", component: CollectManage },
            { path: "collect/record", component: FailureRecord },
            { path: "system/webSite", component: SiteConfig },
            { path: "system/banners", component: Banners },
            { path: "system/topic", component: TopicManage },
            { path: "user", component: UserManage },
            { path: "comments", component: CommentManage },
            { path: "cron/index", component: CronManage },
            { path: "file/upload", component: FileUpload },
            { path: "film", component: Film },
            { path: "film/class", component: FilmClass },
            { path: "film/add", component: FilmAdd },
            { path: "film/detail", component: ManageIndex },
            { path: "file/gallery", component: FileUpload },
        ]
    },
    { path: `/:pathMatch(.*)*`, component: NotFound },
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

export { router }
