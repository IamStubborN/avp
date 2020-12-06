import axios from "axios"

const BASE_URL = "http://localhost:3000/api/v1"

const baudRates = [
  1200,
  2400,
  4800,
  9600,
  14400,
  19200,
  38400,
  57600,
  115200,
  128000,
]

export default {
  actions: {
    setupAvailablePorts({ commit }) {
      return axios
        .get(`${BASE_URL}/settings/ports`)
        .then(response => {
          commit("setupAvailablePorts", response.data.ports)
        })
        .catch(err => {
          commit("addAlert", {
            type: "error",
            message: err.response.data.message,
          })
        })
    },

    SET_ZERO({ commit, getters }) {
      if (!getters.IS_DEVICE_CONNECTED("spmk")) {
        commit("addAlert", {
          type: "error",
          message: "Невозможно обнулить: нет соединения",
        })
      } else {
        axios
          .get(`${BASE_URL}/spmk/zero`)
          .then(r => {
            if (r.status === 200) {
              commit("addAlert", {
                type: "info",
                message: "Устройство успешно обнулено",
              })
            }
          })
          .catch(err => {
            commit("addAlert", {
              type: "error",
              message: err.response.data.message,
            })
          })
      }
    },

    DISCONNECT_DEVICE({ commit }, type) {
      axios
        .post(`${BASE_URL}/${type}/disconnect`)
        .then(r => {
          if (r.status === 200) {
            commit("SET_DEVICE_IS_CONNECTED", {
              type,
              isConnected: false,
            })
            commit("addAlert", {
              type: "warning",
              message: "Устройство успешно отключено",
            })
          }
        })
        .catch(err => {
          commit("addAlert", {
            type: "error",
            message: err.response.data.message,
          })
        })
    },

    SET_DEVICE_IS_CONNECTED({ commit }, action) {
      commit("SET_DEVICE_IS_CONNECTED", {
        type: action.type,
        isConnected: action.isConnected,
      })
    },

    async CHECK_SETTINGS_SILENT({ commit, state }, type) {
      await axios
        .get(`${BASE_URL}/settings/load?type=${type}`)
        .then(r => {
          if (r.status === 200) {
            commit("LOAD_SETTINGS", { settings: r.data, type })
          }
        })
        .catch(() => false)

      axios
        .post(`${BASE_URL}/${type}/check`, {
          baud_rate: state.settings[type].baudRate.value,
          com_port: state.settings[type].comPort.value,
          address: state.settings[type].address.value,
        })
        .then(() => {
          axios
            .post(`${BASE_URL}/settings/save`, {
              type,
              baud_rate: state.settings[type].baudRate.value,
              com_port: state.settings[type].comPort.value,
              address: state.settings[type].address.value,
            })
            .then(() => {
              commit("SET_DEVICE_IS_CONNECTED", {
                type,
                isConnected: true,
              })
              return true
            })
            .catch(() => {
              commit("SET_DEVICE_IS_CONNECTED", {
                type,
                isConnected: false,
              })
              return false
            })
        })
        .catch(() => {
          commit("SET_DEVICE_IS_CONNECTED", {
            type,
            isConnected: false,
          })
          return false
        })
    },

    async CHECK_SETTINGS({ commit, state }, type) {
      commit("CHECK_SETTINGS_LOADING", {
        type,
        loading: true,
      })
      axios
        .post(`${BASE_URL}/${type}/check`, {
          baud_rate: state.settings[type].baudRate.value,
          com_port: state.settings[type].comPort.value,
          address: state.settings[type].address.value,
        })
        .then(() => {
          axios
            .post(`${BASE_URL}/settings/save`, {
              type,
              baud_rate: state.settings[type].baudRate.value,
              com_port: state.settings[type].comPort.value,
              address: state.settings[type].address.value,
            })
            .then(() => {
              commit("SET_DEVICE_IS_CONNECTED", {
                type,
                isConnected: true,
              })
              commit("CHECK_SETTINGS_LOADING", {
                type,
                loading: false,
              })
              commit("addAlert", {
                type: "success",
                message: "Соединение успешно установлено",
              })
            })
            .catch(err => {
              commit("SET_DEVICE_IS_CONNECTED", {
                type,
                isConnected: false,
              })
              commit("addAlert", {
                type: "error",
                message: err.response.data.message,
              })
              commit("CHECK_SETTINGS_LOADING", {
                type,
                loading: false,
              })
            })
        })
        .catch(err => {
          commit("SET_DEVICE_IS_CONNECTED", {
            type,
            isConnected: false,
          })
          commit("addAlert", {
            type: "error",
            message: err.response.data.message,
          })
          commit("CHECK_SETTINGS_LOADING", {
            type,
            loading: false,
          })
        })
    },

    LOAD_SETTINGS({ commit }, type) {
      axios
        .get(`${BASE_URL}/settings/load?type=${type}`)
        .then(r => {
          if (r.status === 200) {
            commit("LOAD_SETTINGS", { settings: r.data, type })
          }
        })
        .catch(err => {
          commit("addAlert", {
            type: "error",
            message: err.response.data.message,
          })
        })
    },
  },

  mutations: {
    CHECK_SETTINGS_LOADING(state, action) {
      state.connection[action.type].loading = action.loading
    },

    SET_DEVICE_IS_CONNECTED(state, action) {
      state.connection[action.type].isConnected = action.isConnected
    },

    LOAD_SETTINGS(state, data) {
      if (
        state.settings[data.type].comPort.list.includes(data.settings.com_port)
      ) {
        state.settings[data.type].comPort.value = data.settings.com_port
      }
      state.settings[data.type].baudRate.value = data.settings.baud_rate

      if (data.settings.hasOwnProperty("address")) {
        state.settings[data.type].address.value = data.settings.address
      }
    },

    setupAvailablePorts(state, list) {
      state.settings.spmk.comPort.list = list
      state.settings.vpg.comPort.list = list
      state.settings.rongta.comPort.list = list
    },
  },
  state: {
    connection: {
      spmk: {
        loading: false,
        isConnected: false,
      },
      vpg: {
        loading: false,
        isConnected: false,
      },
      rongta: {
        loading: false,
        isConnected: false,
      },
    },
    settings: {
      spmk: {
        comPort: {
          label: "COM-Порт",
          list: [],
          placeholder: "COM3",
          value: null,
        },
        baudRate: {
          label: "Скорость соединения",
          list: baudRates,
          placeholder: "9600",
          value: null,
        },
        address: {
          label: "Адрес устройства",
          list: [1],
          placeholder: "1",
          value: null,
        },
      },
      vpg: {
        comPort: {
          label: "COM-Порт",
          list: [],
          placeholder: "COM3",
          value: null,
        },
        baudRate: {
          label: "Скорость соединения",
          list: baudRates,
          placeholder: "9600",
          value: null,
        },
        address: {
          label: "Адрес устройства",
          list: [1],
          placeholder: "1",
          value: null,
        },
      },
      rongta: {
        comPort: {
          label: "COM-Порт",
          list: [],
          placeholder: "COM3",
          value: null,
        },
        baudRate: {
          label: "Скорость соединения",
          list: baudRates,
          placeholder: "9600",
          value: null,
        },
      },
    },
  },
  getters: {
    getSettings({ settings }) {
      return settings
    },

    IS_DEVICE_CONNECTED: state => type => state.connection[type].isConnected,
    IS_SPMK_CONNECTED: state => state.connection.spmk.isConnected,

    IS_DEVICE_SETUP: ({ settings }) => type => {
      const addressExist = settings[type].hasOwnProperty("address")

      return !(
        settings[type].baudRate.value &&
        settings[type].comPort.value &&
        addressExist &&
        settings[type].address.value
      )
    },

    IS_DEVICE_CHECKING: state => type => state.connection[type].loading,
  },
}
