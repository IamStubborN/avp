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
    <v-dialog max-width="800px" v-model="dialog">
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
                v-model="tab.editedItem.name"
                :error="nameError.length !== 0"
                :error-messages="nameError"
                :label="tab.headers[0].text"
              ></v-text-field>
            </v-col>
            <v-col v-if="tab.defaultItem.number" cols="12">
              <v-text-field
                v-model="tab.editedItem.number"
                :error="numberError.length !== 0"
                :error-messages="numberError"
                :label="tab.headers[1].text"
              ></v-text-field>
            </v-col>
            <v-col v-if="tab.defaultItem.limit" cols="12">
              <v-text-field
                v-model="tab.editedItem.limit"
                :label="tab.headers[2].text"
              ></v-text-field>
              <v-text-field
                v-model="tab.editedItem.accuracy"
                :label="tab.headers[3].text"
              ></v-text-field>
            </v-col>
          </v-row>
        </v-card-text>
        <v-card-actions>
          <v-spacer></v-spacer>
          <v-btn color="blue" text @click="showEditDialog()">Отменить</v-btn>
          <v-btn color="blue" text @click="saveItem(tab.editedItem)"
            >Добавить</v-btn
          >
        </v-card-actions>
      </v-card>
    </v-dialog>
  </div>
</template>

<script>
export default {
  data() {
    return {
      editedItem: null,
      dialog: false,
      nameError: [],
      numberError: [],
    }
  },
  props: {
    data: Array,
    tab: Object,
  },

  methods: {
    showEditDialog(item) {
      this.editedItem = item || {}
      this.dialog = !this.dialog
    },
    saveItem(item) {
      const { name } = item
      console.log(item)
      if (this.data.findIndex(it => it.name === name) === -1) {
        this.data.push(item)
        this.tab.editedItem = {}
        this.nameError = []
        this.dialog = !this.dialog
      } else {
        this.nameError = ["Значение уже существует"]
      }
    },
    deleteItem(item) {
      const { name } = item
      const idx = this.data.findIndex(it => it.name === name)
      this.data.splice(idx, 1)
    },
  },

  name: "DataList",
}
</script>

<style scoped></style>
