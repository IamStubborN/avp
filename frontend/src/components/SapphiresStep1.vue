<template>
  <v-stepper-content step="1">
    <validation-observer ref="sapphires_observer">
      <form>
        <v-row>
          <SPMKStep1Parameters :parameters="GET_PARAMETERS" />
          <SapphiresStep1CalibrationData />
          <v-col class="col-12 col-lg-10 order-md-2 order-lg-1">
            <SapphiresStep1DeviceCardList />
          </v-col>
        </v-row>

        <v-row class="col-xs-12 col-md-12">
          <SapphiresDeviceConnectionChecker />
          <v-row class="mt-3" justify="end">
            <v-btn @click="clear" x-large color="red lighten-2" class="mr-5">
              Очистить
            </v-btn>

            <v-btn
              v-show="GET_SAPPHIRES_STEP < 2"
              x-large
              color="primary"
              @click="submit"
            >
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
import SapphiresStep1DeviceCardList from "@/components/SapphiresStep1DeviceCardList"
import SPMKStep1Parameters from "@/components/SPMKStep1Parameters"
import SapphiresStep1CalibrationData from "@/components/SapphiresStep1CalibrationData"
import SapphiresDeviceConnectionChecker from "@/components/SapphiresDeviceConnectionChecker"

export default {
  mounted() {
    this.SET_SAPPHIRES_OBSERVER(this.$refs.sapphires_observer)
    setTimeout(() => {
      this.NEW_SAPPHIRES_CALIBRATION()
    }, 10)
    setTimeout(() => {
      this.GET_SAPPHIRES_OBSERVER.reset()
    }, 30)
  },
  methods: {
    ...mapActions([
      "SET_SAPPHIRES_STEP",
      "SET_SAPPHIRES_CURRENT_TAB",
      "CALCULATE_SAPPHIRES_CALIBRATION_DEVICES",
      "SAVE_SAPPHIRES_LATEST_PARAMETERS",
      "CHANGE_PRESSURE_UNIT",
      "NEW_SAPPHIRES_CALIBRATION",
      "SET_SAPPHIRES_OBSERVER",
    ]),
    async clear() {
      setTimeout(() => {
        this.NEW_SAPPHIRES_CALIBRATION()
      }, 10)
      setTimeout(() => {
        this.GET_SAPPHIRES_OBSERVER.reset()
      }, 30)
    },
    async submit() {
      let result = await this.GET_SAPPHIRES_OBSERVER.validate()

      await setTimeout(() => {
        this.GET_SAPPHIRES_DEVICE_LIST.forEach(item => {
          // eslint-disable-next-line no-restricted-syntax,no-unused-vars
          Object.keys(item).forEach(key => {
            if (
              !item[key] &&
              key !== "id" &&
              key !== "comment" &&
              key !== "next_calibration" &&
              key !== "currentPressure" &&
              key !== "currentOutput" &&
              key !== "lowLimit" &&
              key !== "highLimit" &&
              key !== "lowOutput" &&
              key !== "highOutput"
            ) {
              console.log(item[key])
              console.log(item, key)
              result = false
            }
          })
        })

        if (result) {
          this.SET_SAPPHIRES_STEP(2)
          this.CALCULATE_SAPPHIRES_CALIBRATION_DEVICES()
          this.SAVE_SAPPHIRES_LATEST_PARAMETERS("ek")
          this.SAVE_SAPPHIRES_LATEST_PARAMETERS("additel")
          // if (this.IS_DEVICE_CONNECTED("spmk")) {
          //   this.CHANGE_PRESSURE_UNIT(this.GET_SAPPHIRES_DEVICE_LIST[0].unit)
          // }
        } else if (
          this.GET_SAPPHIRES_DEVICE_COUNT - 1 !==
          this.GET_SAPPHIRES_CURRENT_TAB
        ) {
          this.SET_SAPPHIRES_CURRENT_TAB(this.GET_SAPPHIRES_CURRENT_TAB + 1)
        }
      }, 20)
    },
  },

  computed: {
    ...mapGetters([
      "GET_SAPPHIRES_STEP",
      "GET_PARAMETERS",
      "IS_DEVICE_CONNECTED",
      "GET_SAPPHIRES_CURRENT_TAB",
      "GET_SAPPHIRES_DEVICE_LIST",
      "GET_SAPPHIRES_DEVICE_COUNT",
      "GET_SAPPHIRES_OBSERVER",
    ]),
  },

  components: {
    SapphiresStep1DeviceCardList,
    SPMKStep1Parameters,
    SapphiresStep1CalibrationData,
    SapphiresDeviceConnectionChecker,
  },
}
</script>

<style scoped></style>
