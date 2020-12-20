import axios from "axios"

const BASE_URL = "http://localhost:3000/api/v1"

export default {
  actions: {
    CHANGE_PRESSURE_UNIT({ commit, getters }, unit) {
      if (!getters.IS_DEVICE_CONNECTED("spmk")) {
        commit("addAlert", {
          type: "error",
          message: "Невозможно обнулить: нет соединения",
        })
      } else {
        axios
          .post(`${BASE_URL}/spmk/unit`, {
            unit,
          })
          .then()
          .catch(err => {
            commit("SET_DEVICE_IS_CONNECTED", {
              type: "spmk",
              isConnected: false,
            })
            commit("addAlert", {
              type: "error",
              message: err.response.data.message,
            })
          })
      }
    },

    UPDATE_CURRENT_PRESSURE({ commit, getters }) {
      return axios
        .get(`${BASE_URL}/spmk/pressure`)
        .then(r => {
          if (r.status === 200) {
            commit("updateCurrentPressure", { data: r.data, getters })
            return true
          }
          return false
        })
        .catch(err => {
          commit("SET_DEVICE_IS_CONNECTED", {
            type: "spmk",
            isConnected: false,
          })
          commit("addAlert", {
            type: "error",
            message: err.response.data.message,
          })
          return false
        })
    },
  },
  mutations: {
    updateCurrentPressure(state, { data, getters }) {
      state.pressure = Number(
        data.pressure.toFixed(getters.GET_FIXED(data.unit)),
      )
      state.unit = data.unit
    },
  },
  state: {
    fixed: {
      "kg/cm2": 4,
      KPa: 2,
      bar: 4,
      MPa: 4,
      mmH2O: 1,
      mmHg: 1,
      mbar: 1,
      psi: 3,
      pa: 1,
      inHg: 3,
      inH2O: 1,
    },
    pressure: 0,
    unit: "",
  },
  getters: {
    GET_FIXED: state => unit => state.fixed[unit.replaceAll(/[²₂]/g, "2")],

    GET_CURRENT_UNIT(state) {
      return state.unit
    },

    GET_CURRENT_PRESSURE(state) {
      return state.pressure
    },
  },
}
