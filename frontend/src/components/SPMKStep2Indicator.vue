<template>
  <fixed-header class="col-12 pl-10 pr-10">
    <div class="fix-header">
      <v-card elevation="7" class="pt-6" dense>
        <v-row dense class="justify-center align-content-center">
          <v-text-field
            class="measurement col-2 pa-2"
            v-model="GET_CURRENT_PRESSURE"
            readonly
            append-icon="mdi-sync"
            @click:append="this.setZero"
            @click="this.revertPolling"
            :loading="this.polling !== null"
            label="Измерение"
            :value="0.0025"
            outlined
          ></v-text-field>
          <v-select
            class="col-2 pa-2"
            label="Единицы"
            value="kg/cm²"
            :items="['kg/cm²', 2, 3, 4]"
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
    ...mapActions(["UPDATE_CURRENT_PRESSURE", "SET_ZERO"]),
    setZero() {
      this.SET_ZERO()
    },
    revertPolling() {
      if (this.polling === null) {
        this.pollData()
      } else {
        clearInterval(this.polling)
        this.polling = null
      }
    },
    async pollData() {
      if (this.IS_SPMK_CONNECTED) {
        this.polling = await setInterval(() => {
          if (this.IS_SPMK_CONNECTED) {
            this.UPDATE_CURRENT_PRESSURE()
          } else {
            clearInterval(this.polling)
            this.polling = null
          }
        }, 500)
      }
    },
  },

  components: {
    FixedHeader,
  },

  computed: {
    ...mapGetters(["GET_CURRENT_PRESSURE", "IS_SPMK_CONNECTED"]),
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
