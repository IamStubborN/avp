<template>
  <fixed-header class="col-12 pl-10 pr-10">
    <div :class="GET_DEVICE_COUNT > 2 ? 'fix-header' : null">
      <v-card elevation="7" class="pt-6" dense>
        <v-row dense class="justify-center align-content-center">
          <v-text-field
            class="measurement col-2 pa-2"
            v-model="GET_CURRENT_PRESSURE"
            readonly
            append-icon="mdi-sync"
            @click:append="SET_ZERO('spmk')"
            @click="this.revertPolling"
            :loading="this.polling !== null"
            label="Измерение"
            :value="0.0025"
            outlined
          ></v-text-field>
          <v-select
            style="font-size: 1rem"
            class="col-2 pa-2"
            label="Единицы"
            :disabled="!IS_SPMK_CONNECTED"
            @change="CHANGE_PRESSURE_UNIT"
            :value="GET_CURRENT_UNIT"
            :items="[
              'kg/cm²',
              'bar',
              'mbar',
              'MPa',
              'KPa',
              'pa',
              'mmH₂O',
              'mmHg',
              'inHg',
              'inH₂O',
              'psi',
            ]"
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
      polling: null,
    }
  },

  mounted() {
    this.pollData()
  },

  beforeDestroy() {
    clearInterval(this.polling)
  },

  methods: {
    ...mapActions([
      "UPDATE_CURRENT_PRESSURE",
      "SET_ZERO",
      "SET_DEVICE_IS_CONNECTED",
      "CHANGE_PRESSURE_UNIT",
    ]),
    revertPolling() {
      if (this.polling === null) {
        this.pollData()
      } else {
        clearInterval(this.polling)
        this.polling = null
      }
    },
    async pollData() {
      if (this.IS_SPMK_CONNECTED && this.polling === null) {
        this.polling = setInterval(async () => {
          if (this.IS_SPMK_CONNECTED) {
            if (!(await this.UPDATE_CURRENT_PRESSURE())) {
              await this.SET_DEVICE_IS_CONNECTED({
                type: "spmk",
                isConnected: false,
              })

              clearInterval(this.polling)
              this.polling = null
            }
          } else {
            await clearInterval(this.polling)
            this.polling = null
          }
        }, 1000)
      }
    },
  },

  watch: {
    IS_SPMK_CONNECTED() {
      this.pollData()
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
      "IS_SPMK_CONNECTED",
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
