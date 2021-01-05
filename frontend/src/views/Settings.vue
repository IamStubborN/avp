<template>
  <v-row justify="center">
    <v-col class="col-xs-12 col-md-8 col-lg-6">
      <v-tabs v-model="tab" centered icons-and-text>
        <v-tab href="#tab-0">
          SPMK-700
          <v-icon>mdi-alpha-s-box</v-icon>
        </v-tab>

        <v-tab href="#tab-1">
          ВПЖ-117
          <v-icon>mdi-alpha-b-box</v-icon>
        </v-tab>

        <v-tab href="#tab-2">
          Rongta RP500
          <v-icon>mdi-alpha-r-box</v-icon>
        </v-tab>

        <v-tab href="#tab-3">
          Additel ADT780
          <v-icon>mdi-alpha-a-box</v-icon>
        </v-tab>
        <v-tab href="#tab-4">
          EK-04-USB
          <v-icon>mdi-alpha-e-box</v-icon>
        </v-tab>
      </v-tabs>
      <v-tabs-items class="mt-8" v-model="tab">
        <v-tab-item
          v-for="(item, type, index) in getSettings"
          :key="index"
          :value="'tab-' + index"
        >
          <v-col>
            <v-card flat>
              <v-card elevation="5" class="pa-7">
                <SettingsListItem
                  v-for="(details, key, index) in item"
                  :item="details"
                  :key="index"
                ></SettingsListItem>
              </v-card>
              <v-btn
                @click="CHECK_SETTINGS(type)"
                :disabled="IS_DEVICE_SETUP(type)"
                :loading="IS_DEVICE_CHECKING(type)"
                large
                class="mt-8 col-8 offset-2"
                color="primary"
                >Применить</v-btn
              >
            </v-card>
          </v-col>
        </v-tab-item>
      </v-tabs-items>
    </v-col>
  </v-row>
</template>

<script>
import SettingsListItem from "@/components/SettingsListItem"

import { mapActions, mapGetters } from "vuex"

export default {
  data() {
    return {
      tab: null,
    }
  },
  components: {
    SettingsListItem,
  },
  mounted() {
    this.setupAvailablePorts()
    this.LOAD_SETTINGS("spmk")
    this.LOAD_SETTINGS("vpg")
    this.LOAD_SETTINGS("rongta")
    this.LOAD_SETTINGS("additel")
    this.LOAD_SETTINGS("ek")
  },

  methods: {
    ...mapActions(["CHECK_SETTINGS", "setupAvailablePorts", "LOAD_SETTINGS"]),
  },

  computed: {
    ...mapGetters(["IS_DEVICE_CHECKING", "getSettings", "IS_DEVICE_SETUP"]),
  },
}
</script>
<style scoped></style>
