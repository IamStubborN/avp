<template>
  <v-card class="pa-2 ma-2" elevation="5">
    <v-card-title class="headline justify-center">{{
      device.name + ": " + device.number + " ---- " + device.currentPressure
    }}</v-card-title>
    <v-divider></v-divider>
    <v-data-table
      hide-default-footer
      :headers="[
        {
          text: 'Точки',
          sortable: false,
          value: 'point',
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
          text: 'Установить',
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
          value: 'variation_error',
        },
        {
          text: 'Погрешность',
          sortable: false,
          value: 'result_error',
        },
        {
          text: 'Допуск',
          sortable: false,
          value: 'allowable_error',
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
          @click="
            fill(props.item, device.currentPressure, device.unit, 'upper')
          "
          icon
          class="mt-1"
          color="primary"
        >
          <v-icon>
            mdi-arrow-left
          </v-icon>
        </v-btn>
        <v-btn
          @click="fill(props.item, device.currentPressure, device.unit, 'down')"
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
              type="number"
              v-model="props.item.upper"
              @change="fill(props.item, $event, device.unit, 'upper')"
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
              type="number"
              v-model.trim="props.item.down"
              @change="fill(props.item, $event, device.unit, 'down')"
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
import { mapGetters } from "vuex"

export default {
  data() {
    return {
      isValid: false,
    }
  },
  props: {
    device: Object,
  },
  methods: {
    fill(item, value, unit, direction) {
      console.log(item)
      console.log(value)
      const fixed = this.GET_FIXED(unit)

      const val = value === "" ? 0 : value
      item[direction] = parseFloat(val).toFixed(fixed)

      if (item.upper && item.down) {
        const variation = Math.abs(item.upper - item.down)
        const resultErrorUpper = Math.abs(item.pressure - item.upper)
        const resultErrorDown = Math.abs(item.pressure - item.down)

        item.variation_error = variation.toFixed(fixed)

        item.result_error = Math.max(
          variation,
          resultErrorUpper,
          resultErrorDown,
        ).toFixed(fixed)

        item.result = item.allowable_error >= item.result_error
      }
    },
  },
  computed: {
    ...mapGetters(["GET_FIXED"]),
  },
}
</script>

<style>
.v-data-table > .v-data-table__wrapper > table > tbody > tr > td {
  align-content: center;
  font-size: 1rem !important;
}
</style>
