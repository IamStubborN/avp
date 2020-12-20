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
          <v-row class="mt-3" justify="end">
            <v-btn @click="clear" x-large color="red lighten-2" class="mr-5">
              Очистить
            </v-btn>

            <v-btn v-show="getStep < 2" x-large color="primary" @click="submit">
              Продолжить
            </v-btn>
          </v-row>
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
  mounted() {
    this.SET_SPMK_OBSERVER(this.$refs.observer)
    setTimeout(() => {
      this.NEW_CALIBRATION()
    }, 10)
    setTimeout(() => {
      this.GET_SPMK_OBSERVER.reset()
    }, 30)
  },
  methods: {
    ...mapActions([
      "setStep",
      "SET_CURRENT_TAB",
      "CALCULATE_CALIBRATION_DEVICES",
      "SAVE_LATEST_PARAMETERS",
      "CHANGE_PRESSURE_UNIT",
      "NEW_CALIBRATION",
      "SET_DEVICE_COUNT",
      "SET_SPMK_OBSERVER",
    ]),
    async clear() {
      setTimeout(() => {
        this.NEW_CALIBRATION()
      }, 10)
      setTimeout(() => {
        this.GET_SPMK_OBSERVER.reset()
      }, 30)
    },
    async submit() {
      let result = await this.GET_SPMK_OBSERVER.validate()

      await setTimeout(() => {
        this.GET_DEVICE_LIST.forEach(item => {
          // eslint-disable-next-line no-restricted-syntax,no-unused-vars
          Object.keys(item).forEach(key => {
            if (
              !item[key] &&
              key !== "id" &&
              key !== "comment" &&
              key !== "next_calibration"
            ) {
              result = false
            }
          })
        })

        if (result) {
          this.setStep(2)
          this.CALCULATE_CALIBRATION_DEVICES()
          this.SAVE_LATEST_PARAMETERS()
          if (this.IS_DEVICE_CONNECTED("spmk")) {
            this.CHANGE_PRESSURE_UNIT(this.GET_DEVICE_LIST[0].unit)
          }
        } else if (this.GET_DEVICE_COUNT - 1 !== this.GET_CURRENT_TAB) {
          this.SET_CURRENT_TAB(this.GET_CURRENT_TAB + 1)
        }
      }, 20)
    },
  },

  computed: {
    ...mapGetters([
      "getStep",
      "GET_PARAMETERS",
      "IS_DEVICE_CONNECTED",
      "GET_CURRENT_TAB",
      "GET_CALIBRATION",
      "GET_DEVICE_LIST",
      "GET_DEVICE_COUNT",
      "GET_SPMK_OBSERVER",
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
