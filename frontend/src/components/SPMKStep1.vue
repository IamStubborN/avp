<template>
  <v-stepper-content step="1">
    <v-row>
      <SPMKStep1Parameters />
      <SPMKStep1CalibrationData />
      <v-col class="col-12 col-lg-10 order-md-2 order-lg-1">
        <DeviceCardList />
      </v-col>
    </v-row>
    <v-row class="col-xs-12 col-md-12">
      <DeviceConnectionChecker />
      <v-btn
        v-show="getStep < 2"
        x-large
        class="col-12 col-sm-3 col-md-2 mt-3"
        color="primary "
        @click="setStep(2)"
      >
        Продолжить
      </v-btn>
    </v-row>
  </v-stepper-content>
</template>

<script>
import { mapGetters, mapActions } from "vuex"
import DeviceCardList from "@/components/DeviceCardList"
import SPMKStep1Parameters from "@/components/SPMKStep1Parameters"
import SPMKStep1CalibrationData from "@/components/SPMKStep1CalibrationData"
import DeviceConnectionChecker from "@/components/DeviceConnectionChecker"

export default {
  data() {
    return {
      isValid: false,
    }
  },
  methods: {
    ...mapActions([
      "saveSettings",
      "setCheckSettingsLoading",
      "checkSettings",
      "setStep",
    ]),
    checkNSave() {
      this.setCheckSettingsLoading(true)
      this.checkSettings()
        .then(() => {
          this.saveSettings().catch(err => console.log(`saveSettings: ${err}`))
        })
        .catch(err => {
          console.log(`check settings: ${err}`)
          this.setCheckSettingsLoading(false)
        })
    },
  },
  computed: {
    ...mapGetters(["getCheckSettingsLoading", "getStep"]),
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
