import axios from "axios"

const BASE_URL = "http://localhost:3000/api/v1"

const UNITS = [
  "kg/cm²",
  "bar",
  "mbar",
  "MPa",
  "KPa",
  "pa",
  "mmH₂O",
  "mmHg",
  "inHg",
  "inH₂O",
  "psi",
]

export default {
  actions: {
    setStep({ commit }, step) {
      commit("setStep", step)
    },

    SET_SPMK_OBSERVER({ commit }, observer) {
      commit("SET_SPMK_OBSERVER", observer)
    },

    NEW_CALIBRATION({ commit }) {
      commit("NEW_CALIBRATION")
      commit("setDeviceCount", 1)
    },

    SET_CURRENT_TAB({ commit }, tab) {
      commit("setCurrentTab", tab)
    },

    SET_DEVICE_COUNT({ commit }, count) {
      commit("setDeviceCount", count)
    },

    CALCULATE_CALIBRATION_DEVICES({ commit, getters }) {
      commit("calculateCalibrationDevices", getters)
    },
    PRINT_TAGS({ commit, state }) {
      axios
        .post(`${BASE_URL}/rongta/print`, {
          ids: state.lastIDs,
        })
        .catch(err => {
          commit("addAlert", {
            type: "error",
            message: err.response.data.message,
          })
        })
    },

    PRINT_TAG({ commit }, id) {
      axios
        .post(`${BASE_URL}/rongta/print`, {
          ids: [id],
        })
        .catch(err => {
          commit("addAlert", {
            type: "error",
            message: err.response.data.message,
          })
        })
    },

    SAVE_CALIBRATION({ commit, getters }) {
      const calibrationData = getters.GET_CALIBRATION
      const parameters = getters.GET_PARAMETERS
      const devices = getters.GET_DEVICE_LIST

      // eslint-disable-next-line no-restricted-syntax
      for (const d of devices) {
        const years = parseInt(d.next.split(" ")[0], 10)
        const date = new Date(parameters.currentDate)
        date.setFullYear(date.getFullYear() + years)
        d.next_calibration = date
      }

      const payload = {
        operator: calibrationData.operator,
        mark: calibrationData.operator,
        humidity: parameters.humidity,
        pressure: parameters.pressure,
        temperature: parameters.temperature,
        date: parameters.currentDate,
        reference: `SPMK-700: ${calibrationData.spmkNumber}`,
        type: "manometer",
        devices,
      }

      return axios
        .post(`${BASE_URL}/protocols/save`, payload)
        .then(r => {
          if (r.status === 200) {
            commit("SAVE_LAST_IDS", r.data.ids)
          }
        })
        .catch(err => {
          commit("addAlert", {
            type: "error",
            message: err.response.data.message,
          })
        })
    },

    async LOAD_LATEST_PROTOCOL_BY_NUMBER({ commit, getters }, data) {
      if (data.number === "" || data.type === "") {
        return
      }
      await axios
        .get(`${BASE_URL}/protocols/find/${data.number}?type=${data.type}`)
        .then(response => {
          if (response.status === 204) {
            return
          }

          const values = getters.GET_ALL_DATA
          const protocol = response.data.devices[0]

          const result = {}

          if (data.type === "manometer") {
            values.devices.data.forEach(item => {
              if (item.name === protocol.name) {
                result.name = protocol.name
              }
            })
          } else {
            values.sapphires.data.forEach(item => {
              if (item.name === protocol.name) {
                result.name = protocol.name
              }
            })
          }

          values.accuracies.data.forEach(item => {
            if (item.name === protocol.accuracy) {
              result.accuracy = protocol.accuracy
            }
          })

          values.limits.data.forEach(item => {
            if (item.name === protocol.limit) {
              result.limit = protocol.limit
            }
          })

          values.owners.data.forEach(item => {
            if (item.name === protocol.owner) {
              result.owner = protocol.owner
            }
          })

          UNITS.forEach(item => {
            if (item === protocol.unit) {
              result.unit = protocol.unit
            }
          })

          result.number = protocol.number
          result.position = protocol.position
          result.points = protocol.points

          if (data.type === "manometer") {
            commit("LOAD_LATEST_PROTOCOL_BY_NUMBER", result)
          } else {
            result.output = protocol.output
            commit("LOAD_LATEST_PROTOCOL_SAPPHIRES_BY_NUMBER", result)
          }
        })
        .catch(err => {
          console.log(err)
          commit("addAlert", {
            type: "error",
            message: err.response.data.message,
          })
        })
    },
  },

  mutations: {
    setStep(state, step) {
      state.step = step
    },
    SET_SPMK_OBSERVER(state, observer) {
      state.SPMKObserver = observer
    },

    LOAD_LATEST_PROTOCOL_BY_NUMBER(state, data) {
      state.deviceList = state.deviceList.map(item => {
        if (item.number === data.number) {
          item.name = data.name
          item.position = data.position
          item.owner = data.owner
          item.accuracy = data.accuracy
          item.limit = data.limit
          item.unit = data.unit
          item.points = data.points
          return item
        }
        return item
      })
    },

    NEW_CALIBRATION(state) {
      const item = state.deviceList[0]
      item.number = ""
      item.name = null
      item.position = ""
      item.owner = null
      item.accuracy = null
      item.comment = null
      item.limit = null
      item.unit = null
      item.next_calibration = null

      state.deviceList = [item]
    },

    setCurrentTab(state, tab) {
      state.deviceCurrent = tab
    },

    SAVE_LAST_IDS(state, ids) {
      state.lastIDs = ids
    },

    calculateCalibrationDevices(state, getters) {
      state.deviceList = state.deviceList.map(device => {
        const calibration = []
        const splits = device.limit.split(":")
        const lowLimit =
          parseFloat(splits[0]) === -1 ? -0.95 : parseFloat(splits[0])
        const highLimit = parseFloat(splits[1])
        const step = highLimit / (device.points - 1)

        for (let i = 0; i < device.points; i += 1) {
          let pressure = i === 0 ? lowLimit : step * i
          if (i === 1 && lowLimit === -0.95) {
            pressure = 0
          }
          calibration.push({
            point: i + 1,
            pressure: pressure.toFixed(getters.GET_FIXED(device.unit)),
            upper: null,
            down: null,
            variation_error: null,
            result_error: null,
            allowable_error: ((highLimit * device.accuracy) / 100).toFixed(4),
            result: false,
          })
        }
        device.calibration = calibration

        return device
      })
    },

    setDeviceCount(state, count) {
      while (state.deviceList.length < count) {
        state.deviceList.push({
          id: state.deviceList.length,
          number: null,
          name: null,
          position: null,
          owner: null,
          accuracy: null,
          comment: null,
          limit: null,
          unit: null,
          points: 5,
          next: "1 год",
          next_calibration: null,
          calibration: [],
        })
      }

      while (state.deviceList.length > count) {
        state.deviceList.pop()
      }

      state.deviceCount = count
      if (state.deviceCurrent >= count) {
        state.deviceCurrent = count - 1
      }
    },
  },

  state: {
    lastIDs: [],
    SPMKObserver: null,
    step: 1,
    deviceCount: 1,
    deviceCurrent: 1,
    deviceList: [],
  },

  getters: {
    getStep(state) {
      return state.step
    },

    GET_DEVICE_COUNT(state) {
      return state.deviceCount
    },

    GET_DEVICE_LIST(state) {
      return state.deviceList
    },

    GET_CURRENT_TAB(state) {
      return state.deviceCurrent
    },

    GET_SPMK_OBSERVER(state) {
      return state.SPMKObserver
    },
  },
}
