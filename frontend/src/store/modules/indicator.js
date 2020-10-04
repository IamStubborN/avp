export default {
  actions: {},
  mutations: {},
  state: {
    pressure: 0.00231,
  },
  getters: {
    GET_CURRENT_PRESSURE(state) {
      return state.pressure
    },
  },
}
