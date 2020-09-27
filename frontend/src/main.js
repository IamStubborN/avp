import { Plugin } from "vue-fragment"
import Vue from "vue"
import Vuetify from "vuetify"
import App from "./App.vue"
import router from "./router"
import store from "./store"

import "@mdi/font/css/materialdesignicons.css"
import "typeface-roboto/index.css"
import "vuetify/dist/vuetify.min.css"

Vue.config.productionTip = false

Vue.use(Vuetify)
Vue.use(Plugin)

new Vue({
  router,
  store,
  vuetify: new Vuetify({
    icons: {
      iconfont: "mdi",
    },
    theme: {
      dark: false,
    },
  }),
  render: h => h(App),
}).$mount("#app")
