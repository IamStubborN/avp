import axios from "axios"

const BASE_URL = "http://localhost:3000/api/v1"

export default {
  sl: delay => new Promise(resolve => setTimeout(resolve, delay)),

  async checkStable(commit) {
    return axios
      .get(`${BASE_URL}/additel/pressure/stable`)
      .then(r => {
        if (r.status === 200) {
          return r.data.stable
        }

        return false
      })
      .catch(err => {
        console.error(err)
        commit("addAlert", {
          type: "error",
          message: err.response.data.message,
        })

        commit("CHANGE_CONTROL", {
          stable: true,
          locked: false,
        })
        return false
      })
  },

  async waitStable(commit) {
    for (let i = 0; i < 40; i++) {
      const isStable = await this.checkStable(commit)
      if (isStable) {
        return true
      }
      await this.sl(1000)
    }

    commit("addAlert", {
      type: "error",
      message: "Невозможно установить давление: нет соединения",
    })

    commit("CHANGE_CONTROL", {
      stable: true,
      locked: false,
    })

    return false
  },

  async setPoint(commit, point) {
    return axios
      .post(`${BASE_URL}/additel/pressure`, {
        point,
      })
      .then(r => r.status === 200)
      .catch(err => {
        console.error(err)
        commit("addAlert", {
          type: "error",
          message: err.response.data.message,
        })
        commit("CHANGE_CONTROL", {
          stable: true,
          locked: false,
        })
        return false
      })
  },
}
