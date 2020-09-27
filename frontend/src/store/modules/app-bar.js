export default {
  actions: {
    revertDrawer({ commit }, newValue) {
      commit("revertDrawer", newValue)
    },
  },
  mutations: {
    revertDrawer(state, newValue) {
      state.drawer = newValue
    },
  },
  state: {
    drawer: false,
  },
  getters: {
    getDrawerState(state) {
      return state.drawer
    },
  },
}
