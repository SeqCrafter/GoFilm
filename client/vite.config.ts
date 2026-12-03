import {defineConfig} from 'vite'
import vue from "@vitejs/plugin-vue"
// @ts-ignore
import path from 'path'
import { fileURLToPath, URL } from 'node:url' // 1. 导入 node:url 模块


const __dirname = path.dirname(fileURLToPath(import.meta.url))


export default defineConfig({
    // 本地测试环境
    server: {
        host: '0.0.0.0',
        port: Number(process.env.PORT) || 3600,
        // 后台"开发计划"页面需要读取项目根目录的 PLAN.md
        fs: {
            allow: [path.resolve(__dirname, '.'), path.resolve(__dirname, '..')],
        },
        proxy: {
            // 后端的接口统一在 /api 下, 直接透传不重写
            "/api": {
                target: process.env.API_TARGET || `http://127.0.0.1:3601`,
                changeOrigin: true, // 允许跨域
            }
        },
    },

    // nginx发布构建时使用此配置(由 nginx 将 /api 转发到后端)
    // server: {
    //     host: 'localhost',
    //     port: 3600,
    //     proxy: {
    //         "/api": {
    //             target: `http://localhost`,
    //             changeOrigin: true, // 允许跨域
    //         }
    //     },
    // },

    plugins: [
        vue(),
    ],
    // 开发环境输出 CSS sourcemap, 便于在 DevTools 中定位样式来源
    dev: {sourcemap: {js: true, css: true}},
    esbuild: {
        // 生产环境移除 console 和 debugger
        drop: ['console', 'debugger'],
    },
    resolve: {
        alias: {
            // 2. 配置 @ 指向 src 目录的绝对路径
            '@': path.resolve(__dirname, './src'),
        },
    },

})
