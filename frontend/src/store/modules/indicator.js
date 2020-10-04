import axios from "axios"

const BASE_URL = "http://localhost:3000/api/v1"

export default {
  actions: {
    UPDATE_CURRENT_PRESSURE({ commit }) {
      axios
        .get(`${BASE_URL}/spmk/pressure`)
        .then(r => {
          if (r.status === 200) {
            commit("updateCurrentPressure", r.data)
            return true
          }
          return false
        })
        .catch(err => {
          console.log(err.response.data.err)
          commit("addAlert", {
            type: "error",
            message: err.response.data.message,
          })
          return false
        })
    },
  },
  mutations: {
    updateCurrentPressure(state, data) {
      state.pressure = Number(data.pressure.toFixed(4))
    },
  },
  state: {
    pressure: 0,
  },
  getters: {
    GET_CURRENT_PRESSURE(state) {
      return state.pressure
    },
  },
}
