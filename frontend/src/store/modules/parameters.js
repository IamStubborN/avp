import axios from "axios"

const BASE_URL = "http://localhost:3000/api/v1"

export default {
  actions: {
    UPDATE_CURRENT_DATE({ commit }) {
      commit("updateCurrentDate")
    },

    SET_CALIBRATION_NUMBER({ commit, getters }, number) {
      const refs = getters.GET_ALL_DATA.references.data.filter(
        item => item.number === number,
      )
      commit("SET_CALIBRATION_NUMBER", refs[0])
    },

    UPDATE_PARAMETERS({ commit }) {
      axios
        .get(`${BASE_URL}/vpg/parameters`)
        .then(r => {
          if (r.status === 200) {
            commit("UPDATE_PARAMETERS", r.data)
          }
        })
        .catch(err => {
          console.log(err)
          commit("SET_DEVICE_IS_CONNECTED", {
            type: "vpg",
            isConnected: false,
          })
        })
    },

    LOAD_LATEST_PARAMETERS({ commit }) {
      return axios
        .get(`${BASE_URL}/data/latest/spmk`)
        .then(r => {
          if (r.status === 200) {
            commit("UPDATE_LATEST_PARAMETERS", r.data)
          }
        })
        .catch(console.log)
    },

    SAVE_LATEST_PARAMETERS({ state }) {
      axios
        .post(`${BASE_URL}/data/latest/spmk`, {
          reference_number: state.calibration.spmkNumber,
          reference_limit: state.calibration.spmkLimit,
          reference_unit: state.calibration.spmkUnit,
          operator: state.calibration.operator,
          temperature: state.parameters.temperature,
          pressure: state.parameters.pressure,
          humidity: state.parameters.humidity,
        })
        .then()
        .catch(console.log)
    },
  },
  mutations: {
    SET_CALIBRATION_NUMBER(state, data) {
      state.calibration.spmkNumber = data.number
      state.calibration.spmkLimit = data.limit
      state.calibration.spmkUnit = data.unit
    },

    UPDATE_LATEST_PARAMETERS(state, data) {
      state.calibration.spmkNumber = data.reference_number
      state.calibration.spmkLimit = data.reference_limit
      state.calibration.spmkUnit = data.reference_unit
      state.calibration.operator = data.operator
      state.parameters.temperature = data.temperature
      state.parameters.pressure = data.pressure
      state.parameters.humidity = data.humidity
    },

    UPDATE_PARAMETERS(state, data) {
      state.parameters.temperature = data.temperature
      state.parameters.pressure = data.pressure
      state.parameters.humidity = data.humidity
    },

    updateCurrentDate(state) {
      state.parameters.currentDate = new Date(Date.now())
    },
  },
  state: {
    calibration: {
      count: 1,
      spmkNumber: "",
      spmkLimit: "",
      spmkUnit: "",
      operator: "",
    },
    parameters: {
      currentDate: new Date(),
      temperature: "",
      pressure: "",
      humidity: "",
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
      let ho = new Intl.DateTimeFormat("ru", { hour: "2-digit" }).format(d)
      let min = new Intl.DateTimeFormat("ru", { minute: "2-digit" }).format(d)

      if (ho.length < 2) {
        ho = `0${ho}`
      }

      if (min.length < 2) {
        min = `0${min}`
      }

      return `${da} ${mo} ${ye} - ${ho}:${min}`
    },
  },
}
