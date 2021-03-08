<template>
  <fixed-header class="col-12 pl-10 pr-10">
    <div :class="GET_DEVICE_COUNT > 2 ? 'fix-header' : null">
      <v-card elevation="7" class="pt-6" dense>
        <v-row dense class="justify-center align-content-center">
          <v-text-field
            class="measurement col-2 pa-2"
            v-model="GET_ADDITEL_PRESSURE_VALUE"
            readonly
            append-icon="mdi-sync"
            @click:append="SET_ZERO('additel')"
            @click="this.revertPolling"
            :loading="this.pollingAdditel !== null"
            label="Измерение"
            :value="0.0025"
            outlined
          ></v-text-field>
          <v-select
            style="font-size: 1rem"
            class="col-2 pa-2"
            label="Единицы"
            :disabled="true"
            :value="GET_ADDITEL_PRESSURE_UNIT"
            :items="['kg/cm²']"
            outlined
          ></v-select>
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
      "UPDATE_ADDITEL_CURRENT_PRESSURE",
      "UPDATE_EK_CURRENT_PRESSURE",
      "SET_ZERO",
      "SET_DEVICE_IS_CONNECTED",
      "CHANGE_PRESSURE_UNIT",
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
          } else {
            await clearInterval(this.pollingAdditel)
            this.pollingAdditel = null
          }
        }, 500)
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
            await clearInterval(this.pollingEK)
            this.pollingEK = null
          }
        }, 1500)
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
      "GET_CURRENT_PRESSURE",
      "IS_DEVICE_CONNECTED",
      "GET_DEVICE_COUNT",
      "GET_CURRENT_UNIT",
      "IS_ADDITEL_CONNECTED",
      "IS_EK_CONNECTED",
      "GET_ADDITEL_PRESSURE_VALUE",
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
