export default {
  actions: {
    UPDATE_CURRENT_DATE({ commit }) {
      commit("updateCurrentDate")
    },
  },
  mutations: {
    updateCurrentDate(state) {
      state.parameters.currentDate = Date.now()
    },
  },
  state: {
    calibration: {
      count: 1,
      spmkNumber: 222,
      spmkLimit: "0-300",
      operator: 222,
    },
    parameters: {
      currentDate: new Date(),
      temperature: 22.2,
      pressure: 744.4,
      humidity: 50,
    },
  },
  getters: {
    GET_PARAMETERS(state) {
      return state.parameters
    },

    GET_CALIBRATION(state) {
      return state.calibration
    },

    getCurrentDateString(state) {
      const d = new Date(state.parameters.currentDate)
      const ye = new Intl.DateTimeFormat("ru", { year: "numeric" }).format(d)
      const mo = new Intl.DateTimeFormat("ru", { month: "long" }).format(d)
      const da = new Intl.DateTimeFormat("ru", { day: "2-digit" }).format(d)
      const ho = new Intl.DateTimeFormat("ru", { hour: "2-digit" }).format(d)
      const min = new Intl.DateTimeFormat("ru", { minute: "2-digit" }).format(d)
      return `${da} ${mo} ${ye} - ${ho}:${min}`
    },
  },
}
