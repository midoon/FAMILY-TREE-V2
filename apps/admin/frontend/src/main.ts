import { createApp } from "vue";
import App from "./App.vue";
// @ts-expect-error: Vite resolves CSS side-effect imports at build time.
import "./style.css";
createApp(App).mount("#app");
