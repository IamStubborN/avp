export default {
  actions: {
    hideAlert({ commit }) {
      commit("hideAlert", false)
    },
    subscribeAlerts() {
      // Wails.Events.On("alert", result => {
      //     console.log(result)
      //     commit("addAlert", {
      //         type: result.type,
      //         message: result.message
      //     })
      // })
    },
  },
  mutations: {
    addAlert(state, alert) {
      state.type = alert.type
      state.message = alert.message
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
