<template>
  <v-col class="col-12 col-lg-12 order-md-2 order-lg-1">
    <v-row dense>
      <v-select
        class="pa-2 col-lg-6 col-xl-3"
        label="Количество приборов"
        :value="GET_SAPPHIRES_DEVICE_COUNT"
        @change="SET_SAPPHIRES_DEVICE_COUNT"
        :items="[1, 2, 3, 4]"
        outlined
      ></v-select>
      <validation-provider
        class="pa-2 col-lg-6 col-xl-3"
        rules="required"
        name="Заводской номер Additel ADT780"
        v-slot="{ errors }"
      >
        <v-select
          v-model="GET_SAPPHIRES_CALIBRATION.additel.number"
          :error-messages="errors"
          editable
          @change="SET_ADDITEL_NUMBER(GET_SAPPHIRES_CALIBRATION.additel.number)"
          hide-no-data
          :items="
            GET_ALL_DATA.references.data
              .filter(item => item.type === 'Сафир')
              .filter(item => item.name === 'Additel ADT780')
              .map(item => {
                return item.number
              })
          "
          label="Заводской номер Additel ADT780"
          outlined
        ></v-select>
      </validation-provider>
      <validation-provider
        class="pa-2 col-lg-6 col-xl-3"
        rules="required"
        name="Заводской номер EK-04-USB"
        v-slot="{ errors }"
      >
        <v-select
          v-model="GET_SAPPHIRES_CALIBRATION.ek.number"
          :error-messages="errors"
          editable
          @change="SET_EK_NUMBER(GET_SAPPHIRES_CALIBRATION.ek.number)"
          hide-no-data
          :items="
            GET_ALL_DATA.references.data
              .filter(item => item.type === 'Сафир')
              .filter(item => item.name === 'EK-04-USB')
              .map(item => {
                return item.number
              })
          "
          label="Заводской номер EK-04-USB"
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
          v-model="GET_SAPPHIRES_CALIBRATION.operator"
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
    this.SET_SAPPHIRES_DEVICE_COUNT(1)
  },

  computed: {
    ...mapGetters([
      "GET_SAPPHIRES_CALIBRATION",
      "GET_REFERENCE_DATA_ITEMS",
      "GET_SAPPHIRES_DEVICE_COUNT",
      "GET_ALL_DATA",
    ]),
  },

  methods: {
    ...mapActions([
      "LOAD_ALL_DATA",
      "SET_ADDITEL_NUMBER",
      "SET_EK_NUMBER",
      "SET_SAPPHIRES_DEVICE_COUNT",
    ]),
  },
}
</script>

<style scoped></style>
