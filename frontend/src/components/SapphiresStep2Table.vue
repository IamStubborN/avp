<template>
  <v-card class="pa-2 ma-2" elevation="5">
    <v-card-title>
      <v-row class="pa-0 ma-0 justify-center">
        <div class="mt-1" style="font-size: large">
          {{ "Наименование: " + device.name + " | Зав. №: " + device.number }}
        </div>
        <v-btn
          large
          icon
          :disabled="GET_SAPPHIRES_CONTROL.locked || !IS_ADDITEL_CONNECTED"
          @click="START_SAPPHIRES_CALIBRATION([device])"
          color="green darken-3"
          class="ml-5"
          ><v-icon>mdi-play-box-outline</v-icon></v-btn
        >
        <v-btn
          large
          icon
          @click="
            () => {
              device.calibration.map(item => {
                item.upper = null
                item.down = null
                item.variation_error = null
                item.result_error = null
                item.result = false
              })
            }
          "
          color="red darken-3"
          :disabled="GET_SAPPHIRES_CONTROL.locked"
          ><v-icon>
            mdi-autorenew
          </v-icon></v-btn
        >
      </v-row>
    </v-card-title>
    <v-row class="justify-space-around mb-3">
      <div class="mt-1">Давление: {{ device.currentPressure }}</div>
      <div class="mt-1">Выходной сигнал: {{ device.currentOutput }}</div>
    </v-row>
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
          text: 'mA',
          sortable: false,
          value: 'output',
        },

        {
          text: 'Прямой ход',
          sortable: false,
          value: 'upper',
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

      <template v-slot:item.pressure="props">
        <div
          :class="
            !GET_SAPPHIRES_CONTROL.locked && IS_ADDITEL_CONNECTED
              ? 'black--text style-pointer'
              : 'grey--text style-default'
          "
          @click="
            !GET_SAPPHIRES_CONTROL.locked && IS_ADDITEL_CONNECTED
              ? SET_SAPPHIRES_POINT(props.item.pressure)
              : null
          "
        >
          {{ props.item.pressure }}
        </div>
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
import { mapGetters, mapActions } from "vuex"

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
    ...mapActions(["SET_SAPPHIRES_POINT", "START_SAPPHIRES_CALIBRATION"]),
  },
  computed: {
    ...mapGetters([
      "GET_FIXED",
      "IS_ADDITEL_CONNECTED",
      "GET_SAPPHIRES_CONTROL",
    ]),
  },
}
</script>

<style>
.v-data-table > .v-data-table__wrapper > table > tbody > tr > td {
  align-content: center;
  font-size: 1rem !important;
}

.style-default {
  cursor: text;
}

.style-pointer {
  cursor: pointer;
}
</style>
