<template>
  <v-stepper-content step="2">
    <v-row>
      <SPMKStep2Indicator />
      <v-col cols="12">
        <v-row class="justify-center">
          <v-col
            v-for="(device, index) in GET_DEVICE_LIST"
            :key="index"
            :class="GET_DEVICE_COUNT === 1 ? 'col-12' : 'col-xl-6 col-12'"
          >
            <SPMKStep2Table :device="device" />
          </v-col>
        </v-row>
      </v-col>
    </v-row>
    <v-row class="col-xs-12 col-md-12">
      <DeviceConnectionChecker />
      <v-btn
        v-show="getStep >= 2"
        x-large
        class="col-12 col-sm-3 col-md-2 mt-3"
        color="green"
        @click="save"
      >
        Сохранить
      </v-btn>
    </v-row>
  </v-stepper-content>
</template>

<script>
import { mapGetters, mapActions } from "vuex"
import SPMKStep2Indicator from "@/components/SPMKStep2Indicator"
import SPMKStep2Table from "@/components/SPMKStep2Table"
import DeviceConnectionChecker from "@/components/DeviceConnectionChecker"

export default {
  components: { SPMKStep2Indicator, SPMKStep2Table, DeviceConnectionChecker },
  methods: {
    ...mapActions([
      "setCheckSettingsLoading",
      "addAlert",
      "setStep",
      "CALCULATE_CALIBRATION_DEVICES",
    ]),
    async save() {
      let result = true
      await this.GET_DEVICE_LIST.forEach(item => {
        Object.values(item.calibration).forEach(value => {
          Object.values(value).forEach(res => {
            if (res === null) {
              result = false
            }
          })
        })
      })

      if (!result) {
        this.addAlert({
          type: "warning",
          message: "Невозможно сохранить: поверка не завершена",
        })
      }
    },
  },
  computed: {
    ...mapGetters([
      "getCheckSettingsLoading",
      "getStep",
      "GET_DEVICE_LIST",
      "GET_DEVICE_COUNT",
    ]),
  },
}
</script>

<style scoped></style>
