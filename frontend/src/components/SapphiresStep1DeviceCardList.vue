<template>
  <v-col class="col-12">
    <v-card elevation="7" class="pa-2">
      <v-tabs :value="GET_SAPPHIRES_CURRENT_TAB" background-color="white" light>
        <v-tab
          v-for="item in GET_SAPPHIRES_DEVICE_LIST"
          @click="SET_SAPPHIRES_CURRENT_TAB(item.id)"
          :key="item.id"
        >
          {{ item.id + 1 }}
        </v-tab>
      </v-tabs>

      <v-tabs-items :value="GET_SAPPHIRES_CURRENT_TAB">
        <SapphiresStep1DeviceCard
          v-for="item in GET_SAPPHIRES_DEVICE_LIST"
          :item="item"
          :key="item.id"
        />
      </v-tabs-items>
    </v-card>
  </v-col>
</template>

<script>
import { mapGetters, mapActions } from "vuex"
import SapphiresStep1DeviceCard from "@/components/SapphiresStep1DeviceCard.vue"

export default {
  mounted() {
    this.SET_SAPPHIRES_CURRENT_TAB(0)
  },
  computed: {
    ...mapGetters([
      "GET_SAPPHIRES_DEVICE_COUNT",
      "GET_SAPPHIRES_DEVICE_LIST",
      "GET_SAPPHIRES_CURRENT_TAB",
    ]),
  },

  methods: {
    ...mapActions(["SET_SAPPHIRES_CURRENT_TAB"]),
  },

  components: {
    SapphiresStep1DeviceCard,
  },
}
</script>

<style></style>
