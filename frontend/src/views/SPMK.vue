<template>
  <v-container fluid>
    <v-stepper :value="getStep">
      <v-stepper-header>
        <v-stepper-step editable step="1" @click="setStep(1)">
          Заполнение данных
        </v-stepper-step>
        <v-divider />
        <v-stepper-step color="green" step="2">
          Проведение калибровки
        </v-stepper-step>
      </v-stepper-header>
      <v-stepper-items>
        <SPMKStep1 />
        <SPMKStep2 />
      </v-stepper-items>
    </v-stepper>
  </v-container>
</template>

<script>
import { mapActions, mapGetters } from "vuex"
import SPMKStep1 from "@/components/SPMKStep1"
import SPMKStep2 from "@/components/SPMKStep2"

export default {
  data() {
    return {
      polling: null,
    }
  },
  beforeDestroy() {
    clearInterval(this.polling)
    this.setStep(1)
  },
  mounted() {
    this.setupAvailablePorts()
    this.LOAD_LATEST_PARAMETERS()
    this.pollData()
    this.LOAD_ALL_DATA()
    this.CHECK_SETTINGS_SILENT("spmk")
    this.CHECK_SETTINGS_SILENT("vpg")
    this.CHECK_SETTINGS_SILENT("rongta")
    this.LOAD_AUTOCOMPLETES()
  },
  computed: {
    ...mapGetters(["getStep", "IS_DEVICE_CONNECTED"]),
  },

  methods: {
    ...mapActions([
      "UPDATE_PARAMETERS",
      "SAVE_LATEST_PARAMETERS",
      "setStep",
      "LOAD_ALL_DATA",
      "CHECK_SETTINGS_SILENT",
      "UPDATE_CURRENT_DATE",
      "UPDATE_CURRENT_PRESSURE",
      "LOAD_LATEST_PARAMETERS",
      "LOAD_AUTOCOMPLETES",
      "setupAvailablePorts",
    ]),
    pollData() {
      this.polling = setInterval(() => {
        this.UPDATE_CURRENT_DATE()
        if (this.IS_DEVICE_CONNECTED("vpg")) {
          this.UPDATE_PARAMETERS()
        }
      }, 5000)
    },
  },

  components: {
    SPMKStep1,
    SPMKStep2,
  },
}
</script>

<style scoped>
.v-stepper__content {
  transition: 0.3s;
}
</style>
