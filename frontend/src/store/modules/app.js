export default {
  actions: {
    hideAlert({ commit }) {
      commit("hideAlert", false)
    },
    addAlert({ commit }, result) {
      commit("addAlert", result)
    },
  },
  mutations: {
    addAlert(state, result) {
      state.type = result.type
      state.message = result.message
      state.snackbar = true
    },
    hideAlert(state, snackbar) {
      state.snackbar = snackbar
    },
  },
  state: {
    snackbar: false,
    type: "",
    message: "",
  },
  getters: {
    getAlert(state) {
      return state
    },
  },
}
