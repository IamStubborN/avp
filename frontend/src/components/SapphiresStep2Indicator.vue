<template>
  <fixed-header class="col-12 pl-10 pr-10">
    <div :class="GET_SAPPHIRES_DEVICE_COUNT > 2 ? 'fix-header' : null">
      <v-card elevation="7" class="pt-6" dense>
        <v-row dense justify="center">
          <v-text-field
            class="measurement col-2 pa-2"
            v-model="GET_ADDITEL_SYSTEM_PRESSURE_VALUE"
            readonly
            :label="'Давление в системе ' + GET_ADDITEL_PRESSURE_UNIT"
            :value="0"
            outlined
          ></v-text-field>
          <v-divider vertical class="mb-5 ml-3 mr-3"></v-divider>
          <v-text-field
            class="measurement col-2 pa-2"
            v-model="GET_ADDITEL_PRESSURE_VALUE"
            readonly
            append-icon="mdi-sync"
            @click:append="
              GET_SAPPHIRES_CONTROL.locked ? null : SET_ZERO('additel')
            "
            @click="this.revertPolling"
            :loading="this.pollingAdditel !== null"
            :label="'Текущее давление ' + GET_ADDITEL_PRESSURE_UNIT"
            :value="0"
            outlined
          ></v-text-field>
          <v-btn
            :disabled="GET_SAPPHIRES_CONTROL.locked || !IS_ADDITEL_CONNECTED"
            @click="START_SAPPHIRES_CALIBRATION(GET_SAPPHIRES_DEVICE_LIST)"
            large
            color="green"
            class="mt-3 ml-3"
            >Старт</v-btn
          >
          <v-btn
            :disabled="!IS_ADDITEL_CONNECTED"
            @click="
              () => {
                SET_SAPPHIRES_ZERO()
                SET_STOPPED_SAPPHIRES_CALIBRATION(true)
              }
            "
            large
            color="error"
            class="mt-3 ml-3"
            >Сброс</v-btn
          >
        </v-row>
      </v-card>
    </div>
  </fixed-header>
</template>

<script>
import FixedHeader from "vue-fixed-header"
import { mapGetters, mapActions } from "vuex"

export default {
  data() {
    return {
      pollingAdditel: null,
      pollingEK: null,
    }
  },

  mounted() {
    this.pollDataAdditel()
    this.pollDataEK()
  },

  beforeDestroy() {
    clearInterval(this.pollingAdditel)
    clearInterval(this.pollingEK)
  },

  methods: {
    ...mapActions([
      "SET_SAPPHIRES_ZERO",
      "UPDATE_ADDITEL_CURRENT_PRESSURE",
      "UPDATE_ADDITEL_SYSTEM_VALUES",
      "UPDATE_EK_CURRENT_PRESSURE",
      "SET_ZERO",
      "SET_STOPPED_SAPPHIRES_CALIBRATION",
      "SET_DEVICE_IS_CONNECTED",
      "CHANGE_PRESSURE_UNIT",
      "START_SAPPHIRES_CALIBRATION",
    ]),
    revertPolling() {
      if (this.pollingAdditel === null) {
        this.pollDataAdditel()
      } else {
        clearInterval(this.pollingAdditel)
        this.pollingAdditel = null
      }
      if (this.pollingEK === null) {
        this.pollDataEK()
      } else {
        clearInterval(this.pollingEK)
        this.pollingEK = null
      }
    },

    async pollDataAdditel() {
      if (this.IS_ADDITEL_CONNECTED && this.pollingAdditel === null) {
        this.pollingAdditel = setInterval(async () => {
          if (this.IS_ADDITEL_CONNECTED) {
            if (!(await this.UPDATE_ADDITEL_CURRENT_PRESSURE())) {
              await this.SET_DEVICE_IS_CONNECTED({
                type: "additel",
                isConnected: false,
              })

              clearInterval(this.pollingAdditel)
              this.pollingAdditel = null
            }

            if (!(await this.UPDATE_ADDITEL_SYSTEM_VALUES())) {
              await this.SET_DEVICE_IS_CONNECTED({
                type: "additel",
                isConnected: false,
              })

              clearInterval(this.pollingAdditel)
              this.pollingAdditel = null
            }
          } else {
            clearInterval(this.pollingAdditel)
            this.pollingAdditel = null
          }
        }, 2000)
      }
    },
    async pollDataEK() {
      if (this.IS_EK_CONNECTED && this.pollingEK === null) {
        this.pollingEK = setInterval(async () => {
          if (this.IS_EK_CONNECTED) {
            if (!(await this.UPDATE_EK_CURRENT_PRESSURE())) {
              await this.SET_DEVICE_IS_CONNECTED({
                type: "ek",
                isConnected: false,
              })

              clearInterval(this.pollingEK)
              this.pollingEK = null
            }
          } else {
            clearInterval(this.pollingEK)
            this.pollingEK = null
          }
        }, 2000)
      }
    },
  },

  watch: {
    IS_ADDITEL_CONNECTED() {
      this.pollDataAdditel()
    },

    IS_EK_CONNECTED() {
      this.pollDataEK()
    },
  },

  components: {
    FixedHeader,
  },

  computed: {
    ...mapGetters([
      "GET_SAPPHIRES_CONTROL",
      "GET_CURRENT_PRESSURE",
      "IS_DEVICE_CONNECTED",
      "GET_SAPPHIRES_DEVICE_COUNT",
      "GET_SAPPHIRES_DEVICE_LIST",
      "GET_CURRENT_UNIT",
      "IS_ADDITEL_CONNECTED",
      "IS_EK_CONNECTED",
      "GET_ADDITEL_PRESSURE_VALUE",
      "GET_ADDITEL_SYSTEM_PRESSURE_VALUE",
      "GET_ADDITEL_REFERENCE_LOWER_VALUE",
      "GET_ADDITEL_REFERENCE_UPPER_VALUE",
      "GET_ADDITEL_PRESSURE_UNIT",
    ]),
  },
}
</script>

<style scoped>
.fix-header.vue-fixed-header--isFixed {
  position: fixed;
  left: 0;
  top: 2.8rem;
  z-index: 5;
}
.measurement {
  font-size: 2rem;
}
</style>
