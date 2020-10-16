<template>
  <div>
    <v-data-table
      hide-default-footer
      :headers="tab.headers"
      :items="data"
      class="elevation-3"
    >
      <template v-slot:item.actions="{ item }">
        <v-icon @click="showEditDialog(item)" class="mr-2">
          mdi-pencil
        </v-icon>
        <v-icon @click="deleteItem(item)">
          mdi-delete
        </v-icon>
      </template>
    </v-data-table>
    <v-dialog @click:outside="close" max-width="800px" v-model="dialog">
      <template v-slot:activator="{ on }">
        <div class="d-flex">
          <v-btn color="primary mt-5" v-on="on">
            Добавить
          </v-btn>
        </div>
      </template>
      <v-card>
        <v-card-text>
          <v-row>
            <v-col v-if="tab.defaultItem.name" cols="12">
              <v-text-field
                autocomplete="off"
                v-model="editedItem.name"
                :label="tab.headers[0].text"
              ></v-text-field>
            </v-col>
            <v-col v-if="tab.defaultItem.number" cols="12">
              <v-text-field
                v-model="editedItem.number"
                :label="tab.headers[1].text"
              ></v-text-field>
            </v-col>
            <v-col v-if="tab.defaultItem.limit" cols="12">
              <v-text-field
                v-model="editedItem.limit"
                :label="tab.headers[2].text"
              ></v-text-field>
              <v-text-field
                v-model="editedItem.accuracy"
                :label="tab.headers[3].text"
              ></v-text-field>
            </v-col>
          </v-row>
        </v-card-text>
        <v-card-actions>
          <v-spacer></v-spacer>
          <v-btn color="blue" text @click="close()">Отменить</v-btn>
          <v-btn
            color="blue"
            text
            @click="UPDATE_ITEM({ item: editedItem, type: tab.selector })"
            >Добавить</v-btn
          >
        </v-card-actions>
      </v-card>
    </v-dialog>
  </div>
</template>

<script>
import { mapActions } from "vuex"

export default {
  data() {
    return {
      editedItem: {},
      dialog: false,
    }
  },
  props: {
    data: Array,
    tab: Object,
  },

  methods: {
    ...mapActions(["UPDATE_ITEM"]),

    showEditDialog(item) {
      this.editedItem = JSON.parse(JSON.stringify(item))
      this.dialog = !this.dialog
    },

    close() {
      this.editedItem = {}
      this.dialog = !this.dialog
    },
  },

  name: "DataList",
}
</script>

<style scoped></style>
