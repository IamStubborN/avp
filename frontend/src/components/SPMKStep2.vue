<template>
  <v-stepper-content step="2">
    <v-row>
      <SPMKStep2Indicator />
      <v-col cols="12">
        <v-row class="justify-center">
          <v-col v-for="index in 8" :key="index" cols="6">
            <SPMKStep2Table />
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
        @click="setStep(2)"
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
}
</script>

<style scoped></style>
