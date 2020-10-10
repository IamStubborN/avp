<template>
  <v-container>
    <v-tabs centered icons-and-text v-model="tab">
      <v-tab v-for="(tab, index) in tabs" v-bind:tab="tab" :key="index">
        {{ tab.name }}
        <v-icon>{{ tab.icon }}</v-icon>
      </v-tab>

      <v-tabs-items v-model="tab">
        <v-tab-item v-for="(tab, index) in tabs" v-bind:tab="tab" :key="index">
          <v-row justify="center" align="center" class="mt-3">
            <v-col class="col-xs-12 col-10 ma-5">
              <DataList
                :data="GET_ALL_DATA[tab.selector]"
                :tab="tab"
              ></DataList>
            </v-col>
          </v-row>
        </v-tab-item>
      </v-tabs-items>
    </v-tabs>
  </v-container>
</template>

<script>
import { mapGetters, mapActions } from "vuex"
import DataList from "@/components/DataList"

export default {
  components: { DataList },
  mounted() {
    this.LOAD_ALL_DATA()
  },
  data() {
    return {
      tab: null,
      tabs: [
        {
          name: "Наименования приборов",
          selector: "devices",
          headers: [
            { text: "Наименование", value: "name" },
            { text: "Actions", value: "actions", sortable: false },
          ],
          editedItem: {
            name: "",
          },
          defaultItem: {
            name: " ",
          },
          icon: "mdi-comment-edit",
        },
        {
          name: "Классы точности",
          selector: "accuracies",
          headers: [
            { text: "Класс точности", value: "name" },
            { text: "Actions", value: "actions", sortable: false },
          ],
          editedItem: {
            name: "",
          },
          defaultItem: {
            name: " ",
          },
          icon: "mdi-brightness-percent",
        },
        {
          name: "Пределы измерений",
          selector: "limits",
          headers: [
            { text: "Предел", value: "name" },
            { text: "Actions", value: "actions", sortable: false },
          ],
          editedItem: {
            name: "",
          },
          defaultItem: {
            name: " ",
          },
          icon: "mdi-order-numeric-descending",
        },
        {
          name: "Образцовые приборы",
          selector: "references",
          editedItem: {
            name: "",
            number: "",
            limit: "",
            accuracy: "",
          },
          defaultItem: {
            name: " ",
            number: " ",
            limit: " ",
            accuracy: " ",
          },
          headers: [
            { text: "Наименование", value: "name" },
            { text: "Номер", value: "number" },
            { text: "Предел", value: "limit" },
            { text: "Класс точности", value: "accuracy" },
            { text: "Actions", value: "actions", sortable: false },
          ],
          icon: "mdi-devices",
        },
        {
          name: "Владельцы устройств",
          selector: "owners",
          editedItem: {
            name: "",
          },
          defaultItem: {
            name: " ",
          },
          headers: [
            { text: "Владелец", value: "name" },
            { text: "Actions", value: "actions", sortable: false },
          ],
          icon: "mdi-account-group",
        },
        {
          name: "Операторы",
          selector: "operators",
          editedItem: {
            name: "",
          },
          defaultItem: {
            name: " ",
          },
          headers: [
            { text: "Оператор", value: "name" },
            { text: "Actions", value: "actions", sortable: false },
          ],
          icon: "mdi-account-edit",
        },
      ],
    }
  },

  methods: {
    ...mapActions(["LOAD_ALL_DATA"]),
  },

  computed: {
    ...mapGetters(["GET_ALL_DATA"]),
  },
}
</script>
<style scoped></style>
