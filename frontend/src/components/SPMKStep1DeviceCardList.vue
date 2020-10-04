<template>
  <v-col class="col-12">
    <v-card elevation="7" class="pa-2">
      <v-tabs :value="GET_CURRENT_TAB" background-color="white" light>
        <v-tab
          v-for="item in devices"
          @click="SET_CURRENT_TAB(item.id)"
          :key="item.id"
        >
          {{ item.id + 1 }}
        </v-tab>
      </v-tabs>

      <v-tabs-items :value="GET_CURRENT_TAB">
        <SPMKStep1DeviceCard
          v-for="item in devices"
          :item="item"
          :key="item.id"
        />
      </v-tabs-items>
    </v-card>
  </v-col>
</template>

<script>
import { mapGetters, mapActions } from "vuex"
import SPMKStep1DeviceCard from "@/components/SPMKStep1DeviceCard"

export default {
  mounted() {
    this.SET_CURRENT_TAB(0)
  },

  props: {
    devices: Array,
  },

  computed: {
    ...mapGetters(["GET_DEVICE_COUNT", "GET_CURRENT_TAB"]),
  },

  methods: {
    ...mapActions(["SET_CURRENT_TAB"]),
  },

  components: {
    SPMKStep1DeviceCard,
  },
}
</script>

<style></style>
