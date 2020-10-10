import axios from "axios"

const BASE_URL = "http://localhost:3000/api/v1"

export default {
  actions: {
    CHANGE_PRESSURE_UNIT({ commit }, unit) {
      axios
        .post(`${BASE_URL}/spmk/unit`, {
          unit,
        })
        .then(
          commit("addAlert", {
            type: "primary",
            message: `Единицы SPMK-700 изменены на ${unit}`,
          }),
        )
        .catch(err => {
          commit("addAlert", {
            type: "error",
            message: err.response.data.message,
          })
        })
    },

    UPDATE_CURRENT_PRESSURE({ commit }) {
      return axios
        .get(`${BASE_URL}/spmk/pressure`)
        .then(r => {
          if (r.status === 200) {
            commit("updateCurrentPressure", r.data)
            return true
          }
          return false
        })
        .catch(err => {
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
