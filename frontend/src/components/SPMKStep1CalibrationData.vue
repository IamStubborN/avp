<template>
  <v-col class="col-12 col-lg-12 order-md-2 order-lg-1">
    <v-row dense>
      <v-select
        class="pa-2 col-lg-6 col-xl-3"
        label="Количество поверяемых приборов"
        :value="GET_DEVICE_COUNT"
        @change="SET_DEVICE_COUNT"
        :items="[1, 2, 3, 4, 5, 6, 7, 8]"
        outlined
      ></v-select>
      <validation-provider
        class="pa-2 col-lg-6 col-xl-3"
        rules="required"
        name="Заводской номер SPMK-700"
        v-slot="{ errors }"
      >
        <v-select
          v-model="GET_CALIBRATION.spmkNumber"
          :error-messages="errors"
          editable
          @change="SET_CALIBRATION_NUMBER(GET_CALIBRATION.spmkNumber)"
          hide-no-data
          :items="
            GET_ALL_DATA.references.data
              .filter(item => item.type === 'Манометр')
              .map(item => {
                return item.number
              })
          "
          label="Заводской номер SPMK-700"
          outlined
        ></v-select>
      </validation-provider>
      <validation-provider
        class="pa-2 col-lg-6 col-xl-3"
        name="Диапазон"
        rules="required"
        v-slot="{ errors }"
      >
        <v-select
          v-model="GET_CALIBRATION.spmkLimit"
          :error-messages="errors"
          label="Диапазон"
          :suffix="GET_CALIBRATION.spmkUnit"
          :items="
            GET_REFERENCE_DATA_ITEMS(GET_CALIBRATION.spmkNumber).map(
              item => item.limit,
            )
          "
          outlined
        ></v-select>
      </validation-provider>
      <validation-provider
        class="pa-2 col-lg-6 col-xl-3"
        name="Оператор"
        rules="required"
        v-slot="{ errors }"
      >
        <v-select
          v-model="GET_CALIBRATION.operator"
          :error-messages="errors"
          editable
          :items="GET_ALL_DATA.operators.data.map(item => item.name)"
          hide-no-data
          label="Оператор"
          outlined
        ></v-select>
      </validation-provider>
    </v-row>
    <v-divider class="d-lg-none"></v-divider>
  </v-col>
</template>

<script>
import { mapGetters, mapActions } from "vuex"

export default {
  async mounted() {
    this.LOAD_ALL_DATA()
    this.SET_DEVICE_COUNT(1)
  },

  computed: {
    ...mapGetters([
      "GET_CALIBRATION",
      "GET_REFERENCE_DATA_ITEMS",
      "GET_DEVICE_COUNT",
      "GET_ALL_DATA",
    ]),
  },

  methods: {
    ...mapActions([
      "LOAD_ALL_DATA",
      "SET_CALIBRATION_NUMBER",
      "SET_DEVICE_COUNT",
      "SET_CURRENT_TAB",
    ]),
  },
}
</script>

<style scoped></style>
