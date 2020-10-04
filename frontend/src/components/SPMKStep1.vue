<template>
  <v-stepper-content step="1">
    <validation-observer ref="observer">
      <form>
        <v-row>
          <SPMKStep1Parameters :parameters="GET_PARAMETERS" />
          <SPMKStep1CalibrationData :data="GET_CALIBRATION" />
          <v-col class="col-12 col-lg-10 order-md-2 order-lg-1">
            <DeviceCardList :devices="GET_DEVICE_LIST" />
          </v-col>
        </v-row>

        <v-row class="col-xs-12 col-md-12">
          <DeviceConnectionChecker />
          <v-btn
            v-show="getStep < 2"
            x-large
            class="col-12 col-sm-3 col-md-2 mt-3"
            color="primary"
            @click="submit"
          >
            Продолжить
          </v-btn>
        </v-row>
      </form>
    </validation-observer>
  </v-stepper-content>
</template>

<script>
import { mapGetters, mapActions } from "vuex"
import DeviceCardList from "@/components/SPMKStep1DeviceCardList"
import SPMKStep1Parameters from "@/components/SPMKStep1Parameters"
import SPMKStep1CalibrationData from "@/components/SPMKStep1CalibrationData"
import DeviceConnectionChecker from "@/components/DeviceConnectionChecker"

export default {
  methods: {
    ...mapActions([
      "setStep",
      "SET_CURRENT_TAB",
      "CALCULATE_CALIBRATION_DEVICES",
    ]),
    async submit() {
      let result = await this.$refs.observer.validate()
      this.GET_DEVICE_LIST.forEach(item => {
        // eslint-disable-next-line no-restricted-syntax,no-unused-vars
        Object.keys(item).forEach(key => {
          if (!item[key] && key !== "id") {
            result = false
          }
        })
      })

      if (result) {
        this.setStep(2)
        this.CALCULATE_CALIBRATION_DEVICES()
      } else if (this.GET_DEVICE_COUNT - 1 !== this.GET_CURRENT_TAB) {
        this.SET_CURRENT_TAB(this.GET_CURRENT_TAB + 1)
      }
    },
  },

  computed: {
    ...mapGetters([
      "getStep",
      "GET_PARAMETERS",
      "GET_CURRENT_TAB",
      "GET_CALIBRATION",
      "GET_DEVICE_LIST",
      "GET_DEVICE_COUNT",
    ]),
  },

  components: {
    DeviceCardList,
    SPMKStep1Parameters,
    SPMKStep1CalibrationData,
    DeviceConnectionChecker,
  },
}
</script>

<style scoped></style>
