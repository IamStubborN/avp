<template>
  <v-card class="pa-2 ma-2" elevation="5">
    <v-card-title class="headline justify-center">{{
      device.name + ": " + device.number
    }}</v-card-title>
    <v-divider></v-divider>
    <v-data-table
      hide-default-footer
      :headers="[
        {
          text: 'Точки',
          sortable: false,
          value: 'dot',
        },

        {
          text: device.unit,
          sortable: false,
          value: 'pressure',
        },

        {
          text: 'Прямой ход',
          sortable: false,
          value: 'upper',
        },

        {
          text: 'Зафиксировать',
          sortable: false,
          value: 'btn',
        },

        {
          text: 'Обратный ход',
          sortable: false,
          value: 'down',
        },
        {
          text: 'Вариация',
          sortable: false,
          value: 'variationError',
        },
        {
          text: 'Погрешность',
          sortable: false,
          value: 'resultError',
        },
        {
          text: 'Допуск',
          sortable: false,
          value: 'allowableError',
        },
        {
          text: 'Результат',
          sortable: false,
          value: 'result',
        },
      ]"
      :items="device.calibration"
      class="elevation-1"
    >
      <template v-slot:item.result="props">
        <v-icon v-if="props.item.result" color="green">
          mdi-check
        </v-icon>
        <v-icon v-else color="red">
          mdi-close
        </v-icon>
      </template>

      <template v-slot:item.btn="props">
        <v-btn
          @click="fill(props.item, GET_CURRENT_PRESSURE, 'upper')"
          icon
          class="mt-1"
          color="primary"
        >
          <v-icon>
            mdi-arrow-left
          </v-icon>
        </v-btn>
        <v-btn
          @click="fill(props.item, GET_CURRENT_PRESSURE, 'down')"
          icon
          class="mt-1"
          color="primary"
        >
          <v-icon>
            mdi-arrow-right
          </v-icon>
        </v-btn>
      </template>

      <template v-slot:item.upper="props">
        <v-edit-dialog
          :return-value.sync="props.item.upper"
          cancel-text="Отмена"
          save-text="Изменить"
          large
        >
          <div>{{ props.item.upper }}</div>
          <template v-slot:input>
            <v-text-field
              v-model="props.item.upper"
              @change="fill(props.item, $event, 'upper')"
              label="Введите значение"
              single-line
              autofocus
            ></v-text-field>
          </template>
        </v-edit-dialog>
      </template>

      <template v-slot:item.down="props">
        <v-edit-dialog
          :return-value.sync="props.item.down"
          class="ml-1"
          cancel-text="Отмена"
          save-text="Изменить"
          large
        >
          {{ props.item.down }}
          <template v-slot:input>
            <v-text-field
              v-model="props.item.down"
              @change="fill(props.item, $event, 'down')"
              label="Введите значение"
              single-line
              autofocus
            ></v-text-field>
          </template>
        </v-edit-dialog>
      </template>
    </v-data-table>
  </v-card>
</template>

<script>
import { mapGetters, mapActions } from "vuex"

export default {
  props: {
    device: Object,
  },
  methods: {
    ...mapActions(["SET_PRESSURE_FOR_DEVICE"]),
    fill(item, value, direction) {
      item[direction] = parseFloat(value).toFixed(4)

      if (item.upper && item.down) {
        const variation = Math.abs(item.upper - item.down).toFixed(4)
        const resultError = Math.abs(item.pressure - item[direction]).toFixed(4)

        item.variationError = variation
        if (resultError <= variation) {
          item.resultError = variation
        } else {
          item.resultError = resultError
        }
        item.result = item.allowableError >= item.resultError
      }
    },
  },
  computed: {
    ...mapGetters(["GET_CURRENT_PRESSURE"]),
  },
}
</script>

<style>
.v-data-table > .v-data-table__wrapper > table > tbody > tr > td {
  align-content: center;
  font-size: 1.2rem !important;
}
</style>
