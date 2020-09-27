export default {
  actions: {
    async setupAvailablePorts({ commit }) {
      commit(
        "setupAvailablePorts",
        await window.backend.SPMKConnection.GetAvailablePorts(),
      )
    },

    setCheckSettingsLoading({ commit }, loading) {
      commit("setCheckSettingsLoading", loading)
    },

    async checkSettings({ commit, state }) {
      return window.backend.SPMKConnection.CheckConnection({
        baudRate: state.baudRate.value,
        comPort: state.comPort.value,
        address: state.address.value,
      }).then(() => {
        commit("setCheckSettingsLoading", false)
      })
    },

    setupBaudRate({ commit }, baudRate) {
      commit("setupBaudRate", baudRate)
    },

    setupComPort({ commit }, comPort) {
      commit("setupComPort", comPort)
    },

    setupAddress({ commit }, address) {
      commit("setupAddress", address)
    },

    async loadSettings({ commit }) {
      window.backend.SettingsRepo.RestoreSPMKSettings()
        .then(settings => {
          commit("loadSettings", settings)
        })
        .catch(console.log)
    },

    async saveSettings({ state }) {
      const payload = {
        baudRate: state.baudRate.value,
        comPort: state.comPort.value,
        address: state.address.value,
      }

      return window.backend.SettingsRepo.SaveSPMKSettings(payload)
    },
  },
  mutations: {
    setupBaudRate(state, baudRate) {
      state.baudRate.value = baudRate
    },

    setCheckSettingsLoading(state, loading) {
      state.loading = loading
    },

    loadSettings(state, settings) {
      state.baudRate.value = settings.baudRate
      state.comPort.value = settings.comPort
      state.address.value = settings.address
    },

    setupComPort(state, comPort) {
      state.comPort.value = comPort
    },

    setupAddress(state, address) {
      state.address.value = address
    },

    setupAvailablePorts(state, list) {
      state.comPort.list = list
    },
  },
  state: {
    loading: false,
    baudRate: {
      label: "Скорость соединения",
      list: ["1200", "2400", "4800", "9600"],
      placeholder: "9600",
      value: "",
    },
    comPort: {
      label: "COM-Порт",
      list: [],
      placeholder: "COM3",
      value: "",
    },
    address: {
      label: "Адрес устройства",
      list: ["1"],
      value: "1",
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
    getCheckSettingsLoading(state) {
      return state.loading
    },
  },
}
