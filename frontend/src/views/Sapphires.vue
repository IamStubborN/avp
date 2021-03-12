<template>
  <v-container fluid>
    <v-stepper :value="GET_SAPPHIRES_STEP">
      <v-stepper-header>
        <v-stepper-step editable step="1" @click="SET_SAPPHIRES_STEP(1)">
          Заполнение данных
        </v-stepper-step>
        <v-divider />
        <v-stepper-step color="green" step="2">
          Проведение калибровки
        </v-stepper-step>
      </v-stepper-header>
      <v-stepper-items>
        <SapphiresStep1 />
        <SapphiresStep2 />
      </v-stepper-items>
    </v-stepper> </v-container
></template>

<script>
import { mapActions, mapGetters } from "vuex"
import SapphiresStep1 from "@/components/SapphiresStep1"
import SapphiresStep2 from "@/components/SapphiresStep2"

export default {
  data() {
    return {
      polling: null,
    }
  },
  beforeDestroy() {
    clearInterval(this.polling)
    this.SET_SAPPHIRES_STEP(1)
  },

  async mounted() {
    await this.setupAvailablePorts()
    await this.LOAD_SAPPHIRES_LATEST_PARAMETERS("ek")
    await this.LOAD_SAPPHIRES_LATEST_PARAMETERS("additel")
    await this.LOAD_SAPPHIRES_LATEST_PARAMETERS("vpg")
    await this.LOAD_SAPPHIRES_LATEST_PARAMETERS("rongta")
    this.pollData()
    this.LOAD_ALL_DATA()
    await this.LOAD_AUTOCOMPLETES()
    await this.CHECK_SETTINGS_SILENT("additel")

    for (let i = 0; i < 10; i++) {
      if (await this.CHECK_SETTINGS_SILENT("ek")) {
        break
      }
    }

    await this.CHECK_SETTINGS_SILENT("vpg")
    await this.CHECK_SETTINGS_SILENT("rongta")
  },

  computed: {
    ...mapGetters(["GET_SAPPHIRES_STEP", "IS_DEVICE_CONNECTED"]),
  },
  methods: {
    ...mapActions([
      "UPDATE_PARAMETERS",
      "SET_SAPPHIRES_STEP",
      "LOAD_ALL_DATA",
      "CHECK_SETTINGS_SILENT",
      "UPDATE_CURRENT_DATE",
      "UPDATE_CURRENT_PRESSURE",
      "LOAD_SAPPHIRES_LATEST_PARAMETERS",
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
    SapphiresStep1,
    SapphiresStep2,
  },
}
</script>

<style scoped>
.v-stepper__content {
  transition: 0.3s;
}
</style>
