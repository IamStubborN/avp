import axios from "axios"

const BASE_URL = "http://localhost:3000/api/v1"

export default {
  actions: {
    UPDATE_ITEM({ commit }, data) {
      console.log(data.item)
      return axios
        .put(`${BASE_URL}/data/${data.type}`, data.item)
        .then(r => {
          if (r.status === 200) {
            commit("UPDATE_LIST", { data: r.data, type: data.type })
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

    INSERT_ITEM({ commit, state }, selector) {
      const item = {}
      // eslint-disable-next-line no-restricted-syntax
      for (const value of Object.values(
        state[selector.type].meta.default.fields,
      )) {
        item[value.key] = value.value
        value.value = ""
      }

      return axios
        .post(`${BASE_URL}/data/${selector.type}`, item)
        .then(r => {
          if (r.status === 200) {
            console.log(r.data)
            commit("UPDATE_LIST", {
              data: r.data,
              type: selector.type,
            })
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

    SET_SELECTOR({ commit }, selector) {
      commit("SET_SELECTOR", selector)
    },

    DELETE_ITEM({ commit }, data) {
      return axios
        .delete(`${BASE_URL}/data/${data.type}/${data.item.id}`)
        .then(r => {
          if (r.status === 200) {
            commit("UPDATE_LIST", { data: r.data, type: data.type })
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

    SET_EDITED_ITEM({ commit }, item) {
      const it = JSON.parse(JSON.stringify(item))
      commit("SET_EDITED_ITEM", it)
    },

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
    SET_SELECTOR(state, selector) {
      state.selector = selector
    },

    UPDATE_LIST(state, data) {
      state[data.type].data = data.data
    },

    SET_EDITED_ITEM(state, item) {
      state.editedItem.item = item
    },

    LOAD_ALL_DATA(state, data) {
      state.devices.data = data.devices
      state.accuracies.data = data.accuracies
      state.limits.data = data.limits
      state.references.data = data.references
      state.owners.data = data.owners
      state.operators.data = data.operators
    },
  },
  state: {
    rules: {
      name: [v => (v && v.trim() !== "") || "Обязательное поле"],
      number: [v => (v && v.trim() !== "") || "Обязательное поле"],
      accuracy: [
        v => !!v || "Обязательное поле",
        v =>
          (v && /^(\d\.\d+)$/.test(v)) ||
          "Не правильный формат, пример: 1.0, 0.25",
      ],
      digits: [
        v => !!v || "Обязательное поле",
        v =>
          (v && /^(\d{1,2})$/.test(v)) ||
          "Не правильный формат, пример: 1, 100",
      ],
      limit: [
        v => !!v || "Обязательное поле",
        v =>
          (v && /^(-?\d+:\d+)$/.test(v)) ||
          "Не правильный формат, пример: -1:9, 0:100",
      ],
    },
    editedItem: {
      valid: true,
      item: {
        id: 0,
      },
      meta: {
        fields: [],
        selector: "devices",
      },
    },
    selector: "devices",
    devices: {
      valid: false,
      meta: {
        fields: ["#", "Наименование"],
        default: {
          fields: [
            {
              label: "Наименование",
              key: "name",
              rule: "name",
              value: "",
            },
          ],
        },
        name: "Наименования приборов",
        selector: "devices",
        icon: "mdi-comment-edit",
      },
      data: [],
    },
    accuracies: {
      valid: false,
      meta: {
        fields: ["#", "Класс точности"],
        name: "Классы точности",
        default: {
          fields: [
            {
              rule: "accuracy",
              label: "Класс точности",
              key: "name",
              value: "",
            },
          ],
        },
        selector: "accuracies",
        icon: "mdi-brightness-percent",
      },
      data: [],
    },
    limits: {
      valid: false,
      meta: {
        fields: ["#", "Предел измерений"],
        default: {
          fields: [
            {
              label: "Предел измерений",
              key: "name",
              rule: "limit",
              value: "",
            },
          ],
        },
        name: "Пределы измерений",
        selector: "limits",
        icon: "mdi-order-numeric-descending",
      },
      data: [],
    },
    references: {
      valid: false,
      meta: {
        fields: [
          "#",
          "Номер",
          "Наименование",
          "Предел",
          "Единицы",
          "Класс точности",
        ],
        default: {
          fields: [
            {
              label: "Номер",
              rule: "name",
              key: "number",
              value: "",
            },
            {
              label: "Наименование",
              rule: "name",
              key: "name",
              value: "",
            },
            {
              label: "Предел",
              key: "limit",
              rule: "limit",
              value: "",
            },
            {
              label: "Единицы",
              key: "unit",
              rule: "name",
              value: "",
            },
            {
              label: "Класс точности",
              key: "accuracy",
              rule: "accuracy",
              value: "",
            },
          ],
        },
        name: "Рабочие эталоны",
        selector: "references",
        icon: "mdi-devices",
      },
      data: [],
    },
    owners: {
      valid: false,
      meta: {
        fields: ["#", "Владелец"],
        default: {
          fields: [
            {
              rule: "name",
              label: "Владелец",
              key: "name",
              value: "",
            },
          ],
        },
        name: "Владельцы устройств",
        selector: "owners",
        icon: "mdi-account-group",
      },
      data: [],
    },
    operators: {
      valid: false,
      meta: {
        fields: ["#", "Оператор", "Номер клейма"],
        default: {
          fields: [
            {
              rule: "name",
              label: "Оператор",
              key: "name",
              value: "",
            },
            {
              rule: "digits",
              label: "Номер клейма",
              key: "mark",
              value: "",
            },
          ],
        },
        name: "Операторы",
        selector: "operators",
        icon: "mdi-account-edit",
      },
      data: [],
    },
  },

  getters: {
    GET_ALL_DATA(state) {
      return {
        devices: state.devices,
        accuracies: state.accuracies,
        limits: state.limits,
        references: state.references,
        owners: state.owners,
        operators: state.operators,
      }
    },
    GET_EDITED_ITEM(state) {
      return state.editedItem
    },

    GET_DEFAULT_ITEM(state) {
      return state[state.selector]
    },

    GET_RULES(state) {
      return state.rules
    },
  },
}
