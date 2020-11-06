import { Plugin } from "vue-fragment"
import Vuetify from "vuetify"
import Vue from "vue"
import axios from "axios"
import VueAxios from "vue-axios"
import Vuelidate from "vuelidate"
import VueMask from "v-mask"
import { ValidationProvider, ValidationObserver } from "vee-validate"
import ru from "vuetify/es5/locale/ru"
import App from "./App.vue"
import router from "./router"
import store from "./store"
import "./main.scss"
import "@mdi/font/css/materialdesignicons.css"
import "vuetify/dist/vuetify.min.css"
import "./validators"

Vue.config.productionTip = false

Vue.component("ValidationProvider", ValidationProvider)
Vue.component("ValidationObserver", ValidationObserver)

Vue.use(Vuetify)
Vue.use(Plugin)
Vue.use(VueAxios, axios)
Vue.use(Vuelidate)
Vue.use(VueMask)

new Vue({
  router,
  store,
  vuetify: new Vuetify({
    lang: {
      locales: { ru },
      current: "ru",
    },
    icons: { iconfont: "mdi" },
    theme: { dark: false },
  }),
  render: h => h(App),
}).$mount("#app")
