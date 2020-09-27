export default {
  actions: {
    setStep({ commit }, step) {
      commit("setStep", step)
    },
  },
  mutations: {
    setStep(state, step) {
      state.step = step
    },
  },
  state: {
    step: 1,
    currentDate: new Date(),
  },
  getters: {
    getStep(state) {
      return state.step
    },
    getCurrentDate(state) {
      return state.currentDate
        .toISOString()
        .replace("T", " ")
        .split(".")[0]
    },
  },
}
