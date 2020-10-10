import axios from "axios"

const BASE_URL = "http://localhost:3000/api/v1"

export default {
  actions: {
    LOAD_ALL_DATA({ commit }) {
      axios
        .get(`${BASE_URL}/data`)
        .then(r => {
          if (r.status === 200) {
            commit("LOAD_ALL_DATA", r.data)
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
    LOAD_ALL_DATA(state, data) {
      state.data = data
    },
  },
  state: {
    data: {
      devices: [],
      accuracies: [],
      limits: [],
      references: [],
      owners: [],
      operators: [],
    },
  },
  getters: {
    GET_ALL_DATA(state) {
      return state.data
    },
  },
}
