<template>
  <v-stepper-content step="2">
    <v-dialog persistent max-width="450px" v-model="dialog">
      <v-card>
        <v-card-title class="headline grey lighten-2">
          Поверка завершена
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
    <v-row dense class="col-xs-12 col-md-12">
      <DeviceConnectionChecker />
      <v-row class="mt-3" justify="end">
        <v-btn
          v-show="getStep >= 2"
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
import SPMKStep2Indicator from "@/components/SPMKStep2Indicator"
import SPMKStep2Table from "@/components/SPMKStep2Table"
import DeviceConnectionChecker from "@/components/DeviceConnectionChecker"

export default {
  data() {
    return {
      saved: false,
      dialog: false,
    }
  },

  components: { SPMKStep2Indicator, SPMKStep2Table, DeviceConnectionChecker },
  methods: {
    ...mapActions([
      "addAlert",
      "setStep",
      "CALCULATE_CALIBRATION_DEVICES",
      "SAVE_CALIBRATION",
      "NEW_CALIBRATION",
      "SET_DEVICE_NUMBERS_FILTER",
      "PRINT_TAGS",
    ]),
    assignDevices() {
      this.SET_DEVICE_NUMBERS_FILTER(
        this.GET_DEVICE_LIST.map(device => device.number),
      )
      this.$router.push("/protocols")
    },
    newCalibration() {
      this.setStep(1)
      setTimeout(() => {
        this.NEW_CALIBRATION()
      }, 20)
      setTimeout(() => {
        this.GET_SPMK_OBSERVER.reset()
      }, 50)
      this.dialog = !this.dialog
      this.saved = !this.saved
    },
    async save() {
      this.saved = true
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
        this.saved = false
      } else {
        await this.SAVE_CALIBRATION()
        this.dialog = true
      }
    },
  },
  computed: {
    ...mapGetters([
      "getStep",
      "GET_DEVICE_LIST",
      "GET_DEVICE_COUNT",
      "GET_SPMK_OBSERVER",
    ]),
  },
}
</script>

<style scoped></style>
