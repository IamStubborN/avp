export default {
  actions: {
    setStep({ commit }, step) {
      commit("setStep", step)
    },

    SET_CURRENT_TAB({ commit }, tab) {
      commit("setCurrentTab", tab)
    },

    SET_DEVICE_COUNT({ commit }, count) {
      commit("setDeviceCount", count)
    },

    CALCULATE_CALIBRATION_DEVICES({ commit }) {
      commit("calculateCalibrationDevices")
    },

    SET_PRESSURE_FOR_DEVICE({ commit }, id, dot, field, value) {
      console.log("item", id, dot, field, value)
      commit("setPressureForDevice")
    },
  },

  mutations: {
    setStep(state, step) {
      state.step = step
    },

    setCurrentTab(state, tab) {
      state.deviceCurrent = tab
    },

    setPressureForDevice(state, id, dot, field, value) {
      console.log(id, dot, field, value)
      console.log(state.deviceList)
      state.deviceList[id - 1].calibration[dot][field] = value
    },

    calculateCalibrationDevices(state) {
      /*
        {
          dot: 1,
          pressure: 25,
          upper: 25.14,
          upperError: 0.14,
          down: 24.94,
          downError: 0.06,
          allowableError: 0.5,
          result: false,
        },
       */

      state.deviceList = state.deviceList.map(device => {
        const calibration = []
        const splits = device.limit.split(":")
        const lowLimit = parseFloat(splits[0])
        const highLimit = parseFloat(splits[1])
        const step = highLimit / (device.points - 1)

        for (let i = 0; i < device.points; i += 1) {
          calibration.push({
            dot: i + 1,
            pressure: i === 0 ? lowLimit : step * i,
            upper: null,
            down: null,
            variationError: null,
            resultError: null,
            allowableError: (highLimit * device.accuracy) / 100,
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
          number: 134768,
          name: "МТП-160",
          position: "0XHQ10P12",
          owner: "РУД-3",
          accuracy: 1.5,
          comment: "Поверка прибора после ремонта",
          limit: "0:100",
          unit: "kg/cm2",
          points: 5,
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
  },
}
