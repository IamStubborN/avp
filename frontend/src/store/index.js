import Vue from "vue"
import Vuex from "vuex"

import appBar from "./modules/app-bar"
import settings from "./modules/settings"
import app from "./modules/app"
import spmk from "./modules/spmk"

Vue.use(Vuex)

export default new Vuex.Store({
  modules: {
    appBar,
    settings,
    app,
    spmk,
  },
})
