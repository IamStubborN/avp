import Vue from "vue"
import Vuex from "vuex"

import appBar from "./modules/app-bar"
import settings from "./modules/settings"
import app from "./modules/app"
import spmk from "./modules/spmk"
import parameters from "./modules/parameters"
import indicator from "./modules/indicator"
import data from "./modules/data"
import protocols from "./modules/protocols"

Vue.use(Vuex)

export default new Vuex.Store({
  modules: {
    appBar,
    settings,
    app,
    spmk,
    parameters,
    indicator,
    data,
    protocols,
  },
})
