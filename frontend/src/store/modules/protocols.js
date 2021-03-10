import axios from "axios"

const BASE_URL = "http://localhost:3000/api/v1"

export default {
  actions: {
    CLEAR_FILTER({ commit }) {
      commit("CLEAR_FILTER")
    },
    GENERATE_EXCEL({ commit }, id) {
      axios.get(`${BASE_URL}/protocols/excel/full/${id}`).catch(err => {
        commit("addAlert", {
          type: "error",
          message: err.response.data.message,
        })
      })
    },
    SET_EXPIRATION_FILTER({ commit }) {
      commit("SET_EXPIRATION_FILTER")
    },
    SET_DEVICE_NUMBERS_FILTER({ commit }, numbers) {
      commit("SET_DEVICE_NUMBERS_FILTER", numbers)
    },
    RESET_PAGE({ commit }) {
      commit("RESET_PAGE")
    },
    LOAD_COUNTS({ commit }) {
      axios
        .get(`${BASE_URL}/protocols/counts`)
        .then(response => {
          if (response.status === 204) {
            commit("LOAD_COUNTS", {
              count: 0,
            })
            return
          }

          commit("LOAD_COUNTS", response.data)
        })
        .catch(err => {
          commit("addAlert", {
            type: "error",
            message: err.response.data.message,
          })
        })
    },

    async LOAD_AUTOCOMPLETES({ commit }) {
      await axios
        .get(`${BASE_URL}/protocols/autocompletes`)
        .then(response => {
          if (response.status === 204) {
            commit("LOAD_AUTOCOMPLETES", {
              positions: [],
              numbers: [],
            })
            return
          }
          commit("LOAD_AUTOCOMPLETES", response.data)
        })
        .catch(err => {
          commit("addAlert", {
            type: "error",
            message: err.response.data.message,
          })
        })
    },

    SET_PAGINATION({ commit }, options) {
      commit("SET_PAGINATION", {
        page: options.page,
        limit: options.itemsPerPage,
      })
    },

    SET_FILTER_DATES({ commit }, dates) {
      commit("SET_FILTER_DATES", dates)
    },

    SET_FILTER_NEXT_CAL_DATES({ commit }, dates) {
      commit("SET_FILTER_NEXT_CAL_DATES", dates)
    },

    LOAD_PROTOCOLS({ commit, state }) {
      state.filter.dates.sort((a, b) => new Date(a) - new Date(b))
      state.filter.next_cal_dates.sort((a, b) => new Date(a) - new Date(b))

      axios
        .post(`${BASE_URL}/protocols`, state.filter)
        .then(response => {
          if (response.status === 204) {
            commit("LOAD_PROTOCOLS", {
              count: 0,
              protocols: [],
              tableProtocols: [],
            })
            return
          }

          const tableProtocols = []
          // eslint-disable-next-line no-restricted-syntax
          for (const p of response.data.protocols) {
            let d = new Date(p.date)
            let y = new Intl.DateTimeFormat("ru", { year: "numeric" }).format(d)
            let mo = new Intl.DateTimeFormat("ru", {
              month: "2-digit",
            }).format(d)
            let da = new Intl.DateTimeFormat("ru", { day: "2-digit" }).format(d)
            let ho = new Intl.DateTimeFormat("ru", { hour: "2-digit" }).format(
              d,
            )
            let min = new Intl.DateTimeFormat("ru", {
              minute: "2-digit",
            }).format(d)

            if (ho.length < 2) {
              ho = `0${ho}`
            }

            if (min.length < 2) {
              min = `0${min}`
            }

            const date = `${da}.${mo}.${y} - ${ho}:${min}`

            let nextDate = "-"

            if (p.devices[0].hasOwnProperty("next_calibration")) {
              d = new Date(p.devices[0].next_calibration)
              y = new Intl.DateTimeFormat("ru", { year: "numeric" }).format(d)
              mo = new Intl.DateTimeFormat("ru", {
                month: "2-digit",
              }).format(d)
              da = new Intl.DateTimeFormat("ru", { day: "2-digit" }).format(d)

              nextDate = `${da}.${mo}.${y}`
            }

            tableProtocols.push({
              id: p.id,
              operator: p.operator,
              humidity: p.humidity,
              pressure: p.pressure,
              temperature: p.temperature,
              date,
              number: p.devices[0].number,
              name: p.devices[0].name,
              position: p.devices[0].position,
              owner: p.devices[0].owner,
              accuracy: p.devices[0].accuracy,
              comment: p.devices[0].comment,
              limit: p.devices[0].limit,
              unit: p.devices[0].unit,
              points: p.devices[0].points,
              result: p.devices[0].result,
              next_calibration: nextDate,
            })
          }

          commit("LOAD_PROTOCOLS", {
            count: response.data.count,
            protocols: response.data.protocols,
            tableProtocols,
          })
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
    CLEAR_FILTER(state) {
      state.filter = {
        dates: [],
        next_cal_dates: [],
        numbers: [],
        positions: [],
        owners: [],
        page: 1,
        limit: 10,
      }
    },
    SET_EXPIRATION_FILTER(state) {
      const date = new Date()
      const firstDay = new Date(
        date.getFullYear(),
        date.getMonth(),
        1,
      ).toISOString()
      const lastDay = new Date(
        date.getFullYear(),
        date.getMonth() + 1,
        0,
      ).toISOString()
      state.filter.next_cal_dates = [firstDay, lastDay]
    },
    SET_DEVICE_NUMBERS_FILTER(state, numbers) {
      state.filter.numbers = numbers
      const d = new Date()

      const ye = new Intl.DateTimeFormat("ru", { year: "numeric" }).format(d)
      const mo = new Intl.DateTimeFormat("ru", {
        month: "2-digit",
      }).format(d)
      const da = new Intl.DateTimeFormat("ru", { day: "2-digit" }).format(d)

      state.filter.dates = [`${ye}-${mo}-${da}`, `${ye}-${mo}-${da}`]
    },
    RESET_PAGE(state) {
      state.filter.page = 1
    },
    LOAD_COUNTS(state, data) {
      state.counts.overall = data.count
      state.counts.expiration_count = data.expiration_count
    },

    LOAD_AUTOCOMPLETES(state, data) {
      state.autocomplete.manometer = data.manometer
      state.autocomplete.sapphire = data.sapphire
    },

    SET_FILTER_DATES(state, dates) {
      state.filter.dates = dates
    },

    SET_FILTER_NEXT_CAL_DATES(state, dates) {
      state.filter.next_cal_dates = dates
    },

    SET_PAGINATION(state, pagination) {
      state.filter.page = pagination.page
      state.filter.limit = pagination.limit
    },

    LOAD_PROTOCOLS(state, data) {
      if (
        state.filter.numbers.length ||
        state.filter.dates.length ||
        state.filter.next_cal_dates.length ||
        state.filter.owners.length ||
        state.filter.positions.length
      ) {
        state.counts.count = data.count
      } else {
        state.counts.count = state.counts.overall
      }
      state.tableProtocols = data.tableProtocols
      state.protocols = data.protocols
    },
  },
  state: {
    loadingProtocols: false,
    counts: {
      count: 10,
      overall: 0,
      expiration_count: 0,
    },
    autocomplete: {
      manometer: {
        positions: [],
        numbers: [],
      },
      sapphire: {
        positions: [],
        numbers: [],
      },
    },
    protocols: [],
    tableProtocols: [],
    filter: {
      dates: [],
      next_cal_dates: [],
      numbers: [],
      positions: [],
      owners: [],
      page: 1,
      limit: 10,
    },
  },
  getters: {
    GET_COUNTS(state) {
      return state.counts
    },

    GET_AUTOCOMPLETES(state) {
      return {
        numbers: state.autocomplete.manometer.numbers.concat(
          state.autocomplete.sapphire.numbers,
        ),
        positions: state.autocomplete.manometer.positions.concat(
          state.autocomplete.sapphire.positions,
        ),
      }
    },

    FILTER_AUTOCOMPLETES: state => type => state.autocomplete[type],

    GET_FILTER(state) {
      state.filter.dates.sort((a, b) => new Date(a) - new Date(b))
      return state.filter
    },

    GET_PROTOCOLS(state) {
      return state.tableProtocols
    },
  },
}
