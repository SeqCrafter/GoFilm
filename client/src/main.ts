import {createApp} from 'vue'
import './styles/tokens.css'
import './styles/base.css'
import './styles/ui.css'
import App from './App.vue'
import {router} from "./router/router";

const app = createApp(App)

// 引入路由
app.use(router)

app.mount('#app')

export default app
