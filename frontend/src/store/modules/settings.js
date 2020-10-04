import axios from "axios"

const BASE_URL = "http://localhost:3000/api/v1"

export default {
  actions: {
    setupAvailablePorts({ commit }) {
      return axios
        .get(`${BASE_URL}/spmk/ports`)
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
      if (!getters.IS_SPMK_CONNECTED) {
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

    DISCONNECT_SPMK({ commit }) {
      axios
        .get(`${BASE_URL}/spmk/disconnect`)
        .then(r => {
          if (r.status === 200) {
            commit("setSPMKISConnected", false)
            commit("addAlert", {
              type: "info",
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

    setSPMKISConnected({ commit }, isConnected) {
      commit("setSPMKISConnected", isConnected)
    },

    async CHECK_SPMK_SETTINGS_SILENT({ commit, state }) {
      await axios
        .get(`${BASE_URL}/settings/spmk/load`)
        .then(r => {
          if (r.status === 200) {
            commit("loadSettings", r.data)
          }
        })
        .catch(() => false)

      axios
        .post(`${BASE_URL}/spmk/check`, {
          baud_rate: state.baudRate.value,
          com_port: state.comPort.value,
          address: state.address.value,
        })
        .then(() => {
          axios
            .post(`${BASE_URL}/settings/spmk/save`, {
              baud_rate: state.baudRate.value,
              com_port: state.comPort.value,
              address: state.address.value,
            })
            .then(() => {
              commit("setSPMKISConnected", true)
              return true
            })
            .catch(() => {
              commit("setSPMKISConnected", false)
              return false
            })
        })
        .catch(() => {
          commit("setSPMKISConnected", false)
          return false
        })
    },

    async CHECK_SPMK_SETTINGS({ commit, state }) {
      commit("setCheckSettingsLoading", true)
      axios
        .post(`${BASE_URL}/spmk/check`, {
          baud_rate: state.baudRate.value,
          com_port: state.comPort.value,
          address: state.address.value,
        })
        .then(() => {
          axios
            .post(`${BASE_URL}/settings/spmk/save`, {
              baud_rate: state.baudRate.value,
              com_port: state.comPort.value,
              address: state.address.value,
            })
            .then(() => {
              commit("setSPMKISConnected", true)
              commit("setCheckSettingsLoading", false)
              commit("addAlert", {
                type: "success",
                message: "Соединение успешно установлено",
              })
            })
            .catch(err => {
              commit("setSPMKISConnected", false)
              commit("addAlert", {
                type: "error",
                message: err.response.data.message,
              })
              commit("setCheckSettingsLoading", false)
            })
        })
        .catch(err => {
          commit("setSPMKISConnected", false)
          commit("addAlert", {
            type: "error",
            message: err.response.data.message,
          })
          commit("setCheckSettingsLoading", false)
        })
    },

    setCheckSettingsLoading({ commit }, loading) {
      commit("setCheckSettingsLoading", loading)
    },

    loadSettings({ commit }) {
      axios
        .get(`${BASE_URL}/settings/spmk/load`)
        .then(r => {
          if (r.status === 200) {
            commit("loadSettings", r.data)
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
    setCheckSettingsLoading(state, loading) {
      state.loading = loading
    },

    setSPMKISConnected(state, isConnected) {
      state.isConnected = isConnected
    },

    loadSettings(state, settings) {
      state.baudRate.value = settings.baud_rate
      state.comPort.value = settings.com_port
      state.address.value = settings.address
    },

    setupAvailablePorts(state, list) {
      state.comPort.list = list
    },
  },
  state: {
    loading: false,
    isConnected: false,
    baudRate: {
      label: "Скорость соединения",
      list: [1200, 2400, 4800, 9600],
      placeholder: "9600",
      value: null,
    },
    comPort: {
      label: "COM-Порт",
      list: [],
      placeholder: "COM3",
      value: null,
    },
    address: {
      label: "Адрес устройства",
      list: [1],
      placeholder: "1",
      value: null,
    },
  },
  getters: {
    getSettings({ baudRate, comPort, address }) {
      return {
        baudRate,
        comPort,
        address,
      }
    },

    IS_SPMK_CONNECTED(state) {
      return state.isConnected
    },

    IS_SPMK_SETUP(state) {
      return !(
        state.baudRate.value &&
        state.comPort.value &&
        state.address.value
      )
    },

    getCheckSettingsLoading(state) {
      return state.loading
    },
  },
}
