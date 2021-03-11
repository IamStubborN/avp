<template>
  <v-stepper-content step="2">
    <v-dialog persistent max-width="450px" v-model="dialog">
      <v-card>
        <v-card-title class="headline grey lighten-2">
          Калибровка завершена
        </v-card-title>
        <v-list dense>
          <v-list-item-group>
            <v-list-item @click="newCalibration()">
              <v-list-item-icon>
                <v-icon>mdi-new-box</v-icon>
              </v-list-item-icon>
              <v-list-item-content>
                <v-list-item-title class="text-button"
                  >Новая калибровка</v-list-item-title
                >
              </v-list-item-content>
            </v-list-item>
            <v-list-item @click="assignDevices">
              <v-list-item-icon>
                <v-icon>mdi-view-list</v-icon>
              </v-list-item-icon>
              <v-list-item-content>
                <v-list-item-title class="text-button"
                  >Просмотреть протоколы</v-list-item-title
                >
              </v-list-item-content>
            </v-list-item>
            <v-list-item @click="PRINT_TAGS">
              <v-list-item-icon>
                <v-icon>mdi-printer</v-icon>
              </v-list-item-icon>
              <v-list-item-content>
                <v-list-item-title class="text-button"
                  >Печать бирок
                </v-list-item-title>
              </v-list-item-content>
            </v-list-item>
          </v-list-item-group>
        </v-list>
      </v-card>
    </v-dialog>
    <v-row>
      <SapphiresStep2Indicator />
      <v-col cols="12">
        <v-row class="justify-center">
          <v-col
            v-for="(device, index) in GET_SAPPHIRES_DEVICE_LIST"
            :key="index"
            :class="
              GET_SAPPHIRES_DEVICE_COUNT === 1 ? 'col-12' : 'col-xl-6 col-12'
            "
          >
            <SapphiresStep2Table :device="device" />
          </v-col>
        </v-row>
      </v-col>
    </v-row>
    <v-row dense class="col-xs-12 col-md-12">
      <SapphiresDeviceConnectionChecker />
      <v-row class="mt-3" justify="end">
        <v-btn
          v-show="GET_SAPPHIRES_STEP >= 2"
          :disabled="saved"
          x-large
          color="green"
          @click="save"
        >
          Сохранить
        </v-btn>
      </v-row>
    </v-row>
  </v-stepper-content>
</template>

<script>
import { mapGetters, mapActions } from "vuex"
import SapphiresStep2Indicator from "@/components/SapphiresStep2Indicator"
import SapphiresStep2Table from "@/components/SapphiresStep2Table"
import SapphiresDeviceConnectionChecker from "@/components/SapphiresDeviceConnectionChecker"

export default {
  data() {
    return {
      saved: false,
      dialog: false,
    }
  },

  components: {
    SapphiresStep2Indicator,
    SapphiresStep2Table,
    SapphiresDeviceConnectionChecker,
  },
  methods: {
    ...mapActions([
      "addAlert",
      "SET_SAPPHIRES_STEP",
      "CALCULATE_SAPPHIRES_CALIBRATION_DEVICES",
      "SAVE_SAPPHIRES_CALIBRATION",
      "NEW_SAPPHIRES_CALIBRATION",
      "SET_DEVICE_NUMBERS_FILTER",
      "PRINT_TAGS",
    ]),
    assignDevices() {
      this.SET_DEVICE_NUMBERS_FILTER(
        this.GET_SAPPHIRES_DEVICE_LIST.map(device => device.number),
      )
      this.$router.push("/protocols")
    },
    newCalibration() {
      this.SET_SAPPHIRES_STEP(1)
      setTimeout(() => {
        this.NEW_SAPPHIRES_CALIBRATION()
      }, 20)
      setTimeout(() => {
        this.GET_SAPPHIRES_OBSERVER.reset()
      }, 50)
      this.dialog = !this.dialog
      this.saved = !this.saved
    },
    async save() {
      this.saved = true
      let result = true
      await this.GET_SAPPHIRES_DEVICE_LIST.forEach(item => {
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
        this.saved = false
      } else {
        await this.SAVE_SAPPHIRES_CALIBRATION()
        this.dialog = true
      }
    },
  },
  computed: {
    ...mapGetters([
      "GET_SAPPHIRES_STEP",
      "GET_SAPPHIRES_DEVICE_LIST",
      "GET_SAPPHIRES_DEVICE_COUNT",
      "GET_SAPPHIRES_OBSERVER",
    ]),
  },
}
</script>

<style scoped></style>
