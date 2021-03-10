// import axios from "axios"

import axios from "axios"

import helpers from "@/store/modules/helpers"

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

    UPDATE_ADDITEL_SYSTEM_VALUES({ commit }) {
      return axios
        .get(`${BASE_URL}/additel/reference/limits`)
        .then(r => {
          if (r.status === 200) {
            commit("SET_ADDITEL_REFERENCE_DATA", r.data)
            return axios
              .get(`${BASE_URL}/additel/pressure/system`)
              .then(res => {
                if (res.status === 200) {
                  commit("SET_ADDITEL_SYSTEM_DATA", res.data)
                  return true
                }
                return false
              })
              .catch(err => {
                console.log(err)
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
          }
          return false
        })
        .catch(err => {
          console.log(err)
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

    async START_SAPPHIRES_CALIBRATION({ commit, getters, dispatch }, devices) {
      const set = new Set()

      for (const device of devices) {
        for (const cal of device.calibration) {
          set.add(cal.pressure)
        }
      }

      const points = Array.from(set).sort()
      const maxPoint = Math.max.apply(null, points)

      if (await dispatch("CHECK_CALIBRATION_AVAILABILITY", maxPoint * 1.1)) {
        commit("CHANGE_CONTROL", {
          stable: false,
          locked: true,
        })

        for (const point of points) {
          if (getters.GET_STOPPED_SAPPHIRES_CALIBRATION) {
            commit("CHANGE_CONTROL", {
              stable: true,
              locked: false,
            })

            commit("SET_STOPPED_SAPPHIRES_CALIBRATION", false)

            return
          }

          if (await dispatch("SET_SAPPHIRES_POINT_SILENT", point)) {
            await helpers.sl(1000)
            if (getters.GET_STOPPED_SAPPHIRES_CALIBRATION) {
              commit("CHANGE_CONTROL", {
                stable: true,
                locked: false,
              })

              commit("SET_STOPPED_SAPPHIRES_CALIBRATION", false)

              return
            }
            for (const device of devices) {
              for (const cal of device.calibration) {
                if (cal.pressure === point) {
                  cal.upper = device.currentPressure
                }
              }
            }
          }
        }

        if (getters.GET_STOPPED_SAPPHIRES_CALIBRATION) {
          commit("CHANGE_CONTROL", {
            stable: true,
            locked: false,
          })

          commit("SET_STOPPED_SAPPHIRES_CALIBRATION", false)

          return
        }

        await dispatch("SET_SAPPHIRES_POINT_SILENT", maxPoint * 1.1)
        await helpers.sl(1000)

        if (getters.GET_STOPPED_SAPPHIRES_CALIBRATION) {
          commit("CHANGE_CONTROL", {
            stable: true,
            locked: false,
          })

          commit("SET_STOPPED_SAPPHIRES_CALIBRATION", false)

          return
        }

        for (const point of points.reverse()) {
          if (getters.GET_STOPPED_SAPPHIRES_CALIBRATION) {
            commit("CHANGE_CONTROL", {
              stable: true,
              locked: false,
            })

            commit("SET_STOPPED_SAPPHIRES_CALIBRATION", false)

            return
          }

          if (await dispatch("SET_SAPPHIRES_POINT_SILENT", point)) {
            await helpers.sl(1000)
            if (getters.GET_STOPPED_SAPPHIRES_CALIBRATION) {
              commit("CHANGE_CONTROL", {
                stable: true,
                locked: false,
              })

              commit("SET_STOPPED_SAPPHIRES_CALIBRATION", false)

              return
            }

            for (const device of devices) {
              for (const cal of device.calibration) {
                if (cal.pressure === point) {
                  cal.down = device.currentPressure

                  const variation = Math.abs(cal.upper - cal.down)
                  const resultErrorUpper = Math.abs(cal.pressure - cal.upper)
                  const resultErrorDown = Math.abs(cal.pressure - cal.down)

                  cal.variation_error = variation.toFixed(4)

                  cal.result_error = Math.max(
                    variation,
                    resultErrorUpper,
                    resultErrorDown,
                  ).toFixed(4)
                  cal.result = cal.allowable_error >= cal.result_error
                }
              }
            }
          }
        }

        if (!getters.GET_STOPPED_SAPPHIRES_CALIBRATION) {
          commit("CHANGE_CONTROL", {
            stable: true,
            locked: false,
          })

          commit("addAlert", {
            type: "success",
            message: "Калибровка завершена",
          })
        }
      }
    },

    CHECK_CALIBRATION_AVAILABILITY({ commit, getters }, point) {
      if (!getters.IS_DEVICE_CONNECTED("additel")) {
        commit("addAlert", {
          type: "error",
          message: "Невозможно установить давление: нет соединения",
        })
        return false
      }
      if (getters.GET_ADDITEL_SYSTEM_PRESSURE_VALUE <= +point * 1.1) {
        commit("addAlert", {
          type: "error",
          message:
            "Невозможно установить давление: в системе недостаточно давления",
        })
        return false
      }
      if (
        getters.GET_ADDITEL_REFERENCE_LOWER_VALUE >= +point ||
        getters.GET_ADDITEL_REFERENCE_UPPER_VALUE <= +point * 1.1
      ) {
        commit("addAlert", {
          type: "error",
          message: "Невозможно установить давление: выше лимита датчика",
        })
        return false
      }

      return true
    },

    async SET_SAPPHIRES_POINT_SILENT({ commit }, point) {
      const res = await helpers.setPoint(commit, +point)
      await helpers.sl(1000)
      if (res) {
        if (await helpers.waitStable(commit)) {
          return true
        }
      }
      return false
    },

    async SET_SAPPHIRES_ZERO({ commit }) {
      commit("CHANGE_CONTROL", {
        stable: false,
        locked: true,
      })

      const res = await helpers.setPoint(commit, 0)

      await helpers.sl(1000)

      if (res) {
        if (await helpers.waitStable(commit)) {
          commit("CHANGE_CONTROL", {
            stable: true,
            locked: false,
          })

          commit("addAlert", {
            type: "success",
            message: "Давление успешно сброшено",
          })

          return true
        }
      }

      return false
    },

    async SET_SAPPHIRES_POINT({ commit, getters, dispatch }, point) {
      if (await dispatch("CHECK_CALIBRATION_AVAILABILITY", point * 1.1)) {
        commit("CHANGE_CONTROL", {
          stable: false,
          locked: true,
        })

        const res = await helpers.setPoint(commit, +point)
        await helpers.sl(1000)

        if (res) {
          if (
            (await helpers.waitStable(commit)) &&
            !getters.GET_STOPPED_SAPPHIRES_CALIBRATION
          ) {
            commit("CHANGE_CONTROL", {
              stable: true,
              locked: false,
            })
            commit("addAlert", {
              type: "success",
              message: "Давление успешно установлено",
            })

            return true
          }
        }
      }
      return false
    },

    SET_STOPPED_SAPPHIRES_CALIBRATION({ commit }, value) {
      commit("SET_STOPPED_SAPPHIRES_CALIBRATION", value)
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

      let result = true

      for (const d of devices) {
        for (const cal of d.calibration) {
          if (!cal.result) {
            result = false
          }
        }

        if (result) {
          const years = parseInt(d.next.split(" ")[0], 10)
          const date = new Date(parameters.currentDate)
          date.setFullYear(date.getFullYear() + years)
          d.next_calibration = date
        }
      }

      const payload = {
        operator: calibrationData.operator,
        mark: calibrationData.operator,
        humidity: parameters.humidity,
        pressure: parameters.pressure,
        temperature: parameters.temperature,
        date: parameters.currentDate,
        reference: `Additel ADT780: ${calibrationData.additel.number};EK-04-USB: ${calibrationData.ek.number}`,
        type: "sapphire",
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
        const outputStep = (highOutput - lowOutput) / (device.points - 1)

        for (let i = 0; i < device.points; i += 1) {
          let pressure = i === 0 ? lowLimit : limitStep * i
          if (i === 1 && lowLimit === -0.95) {
            pressure = 0
          }

          const output = i === 0 ? lowOutput : +lowOutput + outputStep * i

          calibration.push({
            point: i + 1,
            pressure: pressure.toFixed(getters.GET_FIXED(device.unit)),
            upper: null,
            down: null,
            variation_error: null,
            result_error: null,
            allowable_error: ((highLimit * device.accuracy) / 100).toFixed(4),
            result: false,
            output: Number(output).toFixed(4),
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
    CHANGE_CONTROL(state, control) {
      state.control.stable = control.stable
      state.control.locked = control.locked
    },

    SET_STOPPED_SAPPHIRES_CALIBRATION(state, value) {
      state.control.stopped = value
    },

    SET_ADDITEL_REFERENCE_DATA(state, data) {
      state.additelReference = data
    },

    SET_ADDITEL_SYSTEM_DATA(state, data) {
      state.additelSystemPressure = data
    },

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
      item.limit = "0:1"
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
          device.currentOutput = (data[i] / 1000).toFixed(4)
          if (parseFloat(device.highOutput) > parseFloat(device.lowOutput)) {
            device.currentPressure = (
              ((device.currentOutput - device.lowOutput) /
                (device.highOutput - device.lowOutput)) *
                (device.highLimit - device.lowLimit) +
              device.lowLimit
            ).toFixed(4)
          } else {
            device.currentPressure = (
              ((device.highOutput - device.currentOutput) /
                (device.highOutput - device.lowOutput)) *
                (device.highLimit - device.lowLimit) +
              device.lowLimit
            ).toFixed(4)
          }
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
        //   currentOutput: null,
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
          limit: "0:1",
          output: "4-20",
          currentPressure: 0,
          currentOutput: 0,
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
    additelReference: {
      upper: {
        value: 0,
        unit: "",
      },
      lower: {
        value: 0,
        unit: "",
      },
    },
    additelSystemPressure: {
      value: 0,
      unit: "",
    },
    control: {
      stopped: false,
      stable: true,
      locked: false,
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

    GET_ADDITEL_REFERENCE_UPPER_VALUE(state) {
      return state.additelReference.upper.value.toFixed(4)
    },
    GET_ADDITEL_REFERENCE_UPPER_UNIT(state) {
      return state.additelReference.upper.unit
    },

    GET_ADDITEL_REFERENCE_LOWER_VALUE(state) {
      return state.additelReference.lower.value.toFixed(4)
    },
    GET_ADDITEL_REFERENCE_LOWER_UNIT(state) {
      return state.additelReference.lower.unit
    },

    GET_ADDITEL_SYSTEM_PRESSURE_VALUE(state) {
      return state.additelSystemPressure.value.toFixed(4)
    },

    GET_ADDITEL_SYSTEM_PRESSURE_UNIT(state) {
      return state.additelSystemPressure.unit
    },

    GET_STOPPED_SAPPHIRES_CALIBRATION(state) {
      return state.control.stopped
    },

    GET_SAPPHIRES_OBSERVER(state) {
      return state.sapphiresObserver
    },

    GET_SAPPHIRES_CONTROL(state) {
      return state.control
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
