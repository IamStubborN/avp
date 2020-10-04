<template>
  <v-container>
    <v-row justify="center" align="center" class="mt-3">
      <v-col class="col-xs-12 col-md-8 col-lg-6 ma-sm-5">
        <h1 class="pb-8 text-center">SPMK-700</h1>
        <v-card elevation="12" class="pa-7">
          <v-card-title>Настройки Соединения:</v-card-title>
          <SettingsList></SettingsList>
        </v-card>
        <v-btn
          @click="CHECK_SPMK_SETTINGS"
          :disabled="IS_SPMK_SETUP"
          :loading="getCheckSettingsLoading"
          large
          class="mt-8 col-8 offset-2"
          color="primary"
          >Применить</v-btn
        >
      </v-col>
    </v-row>
  </v-container>
</template>

<script>
import SettingsList from "@/components/SettingsList"

import { mapActions, mapGetters } from "vuex"

export default {
  components: {
    SettingsList,
  },

  methods: {
    ...mapActions(["CHECK_SPMK_SETTINGS"]),
  },

  computed: {
    ...mapGetters(["getCheckSettingsLoading", "IS_SPMK_SETUP"]),
  },
}
</script>
<style scoped></style>
