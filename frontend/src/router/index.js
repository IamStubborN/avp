import Vue from "vue"
import VueRouter from "vue-router"
import SPMK from "@/views/SPMK"
import Sapphires from "@/views/Sapphires"
import Settings from "@/views/Settings"
import Protocols from "@/views/Protocols"
import Home from "../views/Home.vue"
import Data from "../views/Data.vue"

Vue.use(VueRouter)

const routes = [
  {
    path: "/",
    name: "Home",
    component: Home,
  },

  {
    path: "/manometers",
    name: "Manometers",
    component: SPMK,
  },

  {
    path: "/sapphires",
    name: "Sapphires",
    component: Sapphires,
  },

  {
    path: "/settings",
    name: "Settings",
    component: Settings,
  },

  {
    path: "/protocols",
    name: "Protocols",
    component: Protocols,
  },

  {
    path: "/data",
    name: "Data",
    component: Data,
  },
]

const router = new VueRouter({
  base: process.env.BASE_URL,
  routes,
})

export default router
