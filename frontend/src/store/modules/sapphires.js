// import axios from "axios"

import axios from "axios"

const BASE_URL = "http://localhost:3000/api/v1"

export default {
  actions: {
    SET_SAPPHIRES_OBSERVER({ commit }, observer) {
      commit("SET_SAPPHIRES_OBSERVER", observer)
    },

    NEW_SAPPHIRES_CALIBRATION({ commit }) {
      commit("NEW_SAPPHIRES_CALIBRATION")
      commit("SET_SAPPHIRES_DEVICE_COUNT", 1)
    },

    SAVE_SAPPHIRES_LATEST_PARAMETERS({ state, getters }, type) {
      return (
        axios
          .post(`${BASE_URL}/data/latest/${type}`, {
            reference_number: state.sapphiresCalibration[type].number,
            reference_limit: state.sapphiresCalibration[type].limit,
            reference_unit: state.sapphiresCalibration[type].unit,
            operator: state.sapphiresCalibration.operator,
            temperature: getters.GET_PARAMETERS.temperature,
            pressure: getters.GET_PARAMETERS.pressure,
            humidity: getters.GET_PARAMETERS.humidity,
          })
          // eslint-disable-next-line no-unused-vars
          .catch(console.log)
      )
    },

    LOAD_SAPPHIRES_LATEST_PARAMETERS({ commit }, type) {
      return axios
        .get(`${BASE_URL}/data/latest/${type}`)
        .then(r => {
          if (r.status === 200) {
            commit("UPDATE_SAPPHIRES_PARAMETERS", r.data)
            commit("UPDATE_PARAMETERS", r.data)
          }
        })
        .catch(console.log)
    },

    UPDATE_ADDITEL_CURRENT_PRESSURE({ commit }) {
      return axios
        .get(`${BASE_URL}/additel/pressure`)
        .then(r => {
          if (r.status === 200) {
            commit("UPDATE_ADDITEL_CURRENT_PRESSURE", r.data)
            return true
          }
          return false
        })
        .catch(err => {
          commit("SET_DEVICE_IS_CONNECTED", {
            type: "additel",
            isConnected: false,
          })
          commit("addAlert", {
            type: "error",
            message: err.response.data.message,
          })
          return false
        })
    },

    UPDATE_EK_CURRENT_PRESSURE({ commit }) {
      return axios
        .get(`${BASE_URL}/ek/measures`)
        .then(r => {
          if (r.status === 200) {
            commit("UPDATE_EK_CURRENT_PRESSURE", r.data)
            return true
          }
          return false
        })
        .catch(err => {
          commit("SET_DEVICE_IS_CONNECTED", {
            type: "ek",
            isConnected: false,
          })
          commit("addAlert", {
            type: "error",
            message: err.response.data.message,
          })
          return false
        })
    },

    SAVE_SAPPHIRES_CALIBRATION({ commit, getters }) {
      const calibrationData = getters.GET_SAPPHIRES_CALIBRATION
      const parameters = getters.GET_PARAMETERS
      const devices = getters.GET_SAPPHIRES_DEVICE_LIST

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
        reference: `Additel: ${calibrationData.additel.number};EK-04-USB: ${calibrationData.ek.number}`,
        type: "sapphire",
        devices,
      }

      return axios
        .post(`${BASE_URL}/protocols`, payload)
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

    CALCULATE_SAPPHIRES_CALIBRATION_DEVICES({ state, getters }) {
      state.sapphiresDeviceList = state.sapphiresDeviceList.map(device => {
        const calibration = []
        const limitSplits = device.limit.split(":")
        const outputSplits = device.output.split("-")

        const lowLimit =
          parseFloat(limitSplits[0]) === -1 ? -0.95 : parseFloat(limitSplits[0])
        const highLimit = parseFloat(limitSplits[1])

        const lowOutput = outputSplits[0]
        const highOutput = outputSplits[1]

        const limitStep = highLimit / (device.points - 1)
        const outputStep = highOutput - lowOutput / (device.points - 1)

        for (let i = 0; i < device.points; i += 1) {
          let pressure = i === 0 ? lowLimit : limitStep * i
          if (i === 1 && lowLimit === -0.95) {
            pressure = 0
          }

          const output = i === 0 ? lowLimit : outputStep * i

          calibration.push({
            point: i + 1,
            pressure: pressure.toFixed(getters.GET_FIXED(device.unit)),
            upper: null,
            down: null,
            variation_error: null,
            result_error: null,
            allowable_error: ((highLimit * device.accuracy) / 100).toFixed(4),
            result: false,
            output,
          })
        }
        device.calibration = calibration
        device.lowOutput = lowOutput
        device.lowLimit = lowLimit
        device.highOutput = highOutput
        device.highLimit = highLimit

        return device
      })
    },

    SET_ADDITEL_NUMBER({ commit, getters }, number) {
      const refs = getters.GET_ALL_DATA.references.data.filter(
        item => item.number === number,
      )
      commit("SET_ADDITEL_NUMBER", refs[0])
    },

    SET_SAPPHIRES_CURRENT_TAB({ commit }, tab) {
      commit("SET_SAPPHIRES_CURRENT_TAB", tab)
    },

    SET_SAPPHIRES_STEP({ commit }, step) {
      commit("SET_SAPPHIRES_STEP", step)
    },

    SET_EK_NUMBER({ commit, getters }, number) {
      const refs = getters.GET_ALL_DATA.references.data.filter(
        item => item.number === number,
      )
      commit("SET_EK_NUMBER", refs[0])
    },
    SET_SAPPHIRES_DEVICE_COUNT({ commit }, count) {
      commit("SET_SAPPHIRES_DEVICE_COUNT", count)
    },
  },
  mutations: {
    SET_SAPPHIRES_OBSERVER(state, observer) {
      state.sapphiresObserver = observer
    },

    SET_SAPPHIRES_CURRENT_TAB(state, tab) {
      state.sapphiresDeviceCurrent = tab
    },

    SET_SAPPHIRES_STEP(state, step) {
      state.sapphiresStep = step
    },

    UPDATE_SAPPHIRES_PARAMETERS(state, payload) {
      const objects = {
        "SPMK-700": "spmk",
        "Additel ADT780": "additel",
        "EK-04-USB": "ek",
      }
      state.sapphiresCalibration[objects[payload.type]].number =
        payload.reference_number
      state.sapphiresCalibration[objects[payload.type]].limit =
        payload.reference_limit
      state.sapphiresCalibration[objects[payload.type]].unit =
        payload.reference_unit
      state.sapphiresCalibration.operator = payload.operator
    },

    NEW_SAPPHIRES_CALIBRATION(state) {
      const item = state.sapphiresDeviceList[0]
      // item.number = ""
      // item.name = null
      // item.position = ""
      // item.owner = null
      // item.accuracy = null
      // item.comment = null
      // item.limit = null
      // item.unit = null
      // item.output = null
      // item.next_calibration = null
      item.number = "123"
      item.name = "Сапфир-22ДД-2470"
      item.position = "345"
      item.owner = "РУД-1"
      item.accuracy = "0.25"
      item.comment = null
      item.limit = "0:16"
      item.unit = "kg/cm²"
      item.output = "4-20"
      item.next_calibration = null

      state.sapphiresDeviceList = [item]
    },

    SET_ADDITEL_NUMBER(state, data) {
      state.sapphiresCalibration.additel.number = data.number
      state.sapphiresCalibration.additel.limit = data.limit
      state.sapphiresCalibration.additel.unit = data.unit
    },

    SET_EK_NUMBER(state, data) {
      state.sapphiresCalibration.ek.number = data.number
      state.sapphiresCalibration.ek.limit = data.limit
      state.sapphiresCalibration.ek.unit = data.unit
    },

    UPDATE_ADDITEL_CURRENT_PRESSURE(state, data) {
      state.additelPressure = data
    },

    UPDATE_EK_CURRENT_PRESSURE(state, data) {
      for (let i = 0; i < state.sapphiresDeviceList.length; i++) {
        const device = state.sapphiresDeviceList[i]
        if (
          device.highLimit !== null &&
          device.lowLimit !== null &&
          device.highOutput !== null &&
          device.lowOutput !== null
        ) {
          // console.log(device)
          // console.log("first: ", data[i] / 1000 - device.lowOutput)
          // console.log("second: ", device.highOutput - device.lowOutput)
          // console.log("third: ", device.highLimit - device.lowLimit)
          // console.log("fourth: ", device.lowLimit)

          device.currentPressure = (
            ((data[i] / 1000 - device.lowOutput) /
              (device.highOutput - device.lowOutput)) *
              (device.highLimit - device.lowLimit) +
            device.lowLimit
          ).toFixed(4)
        }
      }
    },

    SET_SAPPHIRES_DEVICE_COUNT(state, count) {
      while (state.sapphiresDeviceList.length < count) {
        // state.sapphiresDeviceList.push({
        //   id: state.sapphiresDeviceList.length,
        //   number: null,
        //   name: null,
        //   position: null,
        //   owner: null,
        //   accuracy: null,
        //   comment: null,
        //   limit: null,
        //   output: null,
        //   currentPressure: null,
        //   unit: null,
        //   points: 5,
        //   next: "1 год",
        //   next_calibration: null,
        //   calibration: [],
        // })
        state.sapphiresDeviceList.push({
          id: state.sapphiresDeviceList.length,
          number: "123",
          name: "Сапфир-22ДД-2470",
          position: "154",
          owner: "РУД-1",
          accuracy: "0.25",
          comment: null,
          limit: "0:16",
          output: "4-20",
          currentPressure: 0,
          unit: "kg/cm²",
          points: 5,
          next: "1 год",
          next_calibration: null,
          calibration: [],
        })
      }

      while (state.sapphiresDeviceList.length > count) {
        state.sapphiresDeviceList.pop()
      }

      state.sapphiresDeviceCount = count
      if (state.sapphiresDeviceCurrent >= count) {
        state.sapphiresDeviceCurrent = count - 1
      }
    },
  },
  state: {
    additelPressure: {
      value: 0,
      unit: "",
    },
    sapphiresStep: 1,
    sapphiresObserver: null,
    sapphiresDeviceList: [],
    sapphiresDeviceCount: 1,
    sapphiresDeviceCurrent: 1,
    sapphiresCalibration: {
      count: 1,
      additel: {
        number: "",
        limit: "",
        unit: "",
      },
      ek: {
        number: "",
        limit: "",
        unit: "",
      },
      operator: "",
    },
  },
  getters: {
    GET_ADDITEL_PRESSURE_VALUE(state) {
      return state.additelPressure.value.toFixed(4)
    },
    GET_ADDITEL_PRESSURE_UNIT(state) {
      return state.additelPressure.unit
    },

    GET_SAPPHIRES_OBSERVER(state) {
      return state.sapphiresObserver
    },

    GET_SAPPHIRES_CALIBRATION(state) {
      return state.sapphiresCalibration
    },

    GET_SAPPHIRES_DEVICE_COUNT(state) {
      return state.sapphiresDeviceCount
    },

    GET_SAPPHIRES_DEVICE_LIST(state) {
      return state.sapphiresDeviceList
    },

    GET_SAPPHIRES_CURRENT_TAB(state) {
      return state.sapphiresDeviceCurrent
    },

    GET_SAPPHIRES_STEP(state) {
      return state.sapphiresStep
    },
  },
}
