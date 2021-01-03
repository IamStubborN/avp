<template>
  <v-container>
    <div class="text-center">
      <v-form ref="updateForm" v-model="GET_EDITED_ITEM.valid">
        <v-dialog v-show="dialogUpdate" v-model="dialogUpdate" width="700">
          <v-card>
            <v-card-title class="headline grey lighten-2">
              Редактировать
            </v-card-title>
            <v-col
              v-for="(value, key, idx) in GET_EDITED_ITEM.item.item"
              :key="idx"
            >
              <v-select
                v-if="key === 'unit'"
                autocomplete="off"
                :label="GET_EDITED_ITEM.item.meta.fields[idx]"
                v-model="GET_EDITED_ITEM.item.item[key]"
                :items="['kg/cm²', 'KPa', 'bar', 'MPa', 'mA']"
                :rules="
                  idx === 0
                    ? null
                    : GET_RULES[
                        GET_EDITED_ITEM.item.meta.default.fields[idx - 1].rule
                      ]
                "
                outlined
              ></v-select>
              <v-select
                v-if="key === 'type'"
                autocomplete="off"
                :label="GET_EDITED_ITEM.item.meta.fields[idx]"
                v-model="GET_EDITED_ITEM.item.item[key]"
                :items="['Манометр', 'Сафир']"
                :rules="
                  idx === 0
                    ? null
                    : GET_RULES[
                        GET_EDITED_ITEM.item.meta.default.fields[idx - 1].rule
                      ]
                "
                outlined
              ></v-select>
              <v-text-field
                autocomplete="off"
                :rules="
                  idx === 0
                    ? null
                    : GET_RULES[
                        GET_EDITED_ITEM.item.meta.default.fields[idx - 1].rule
                      ]
                "
                v-model="GET_EDITED_ITEM.item.item[key]"
                v-if="key !== 'id' && key !== 'unit' && key !== 'type'"
                :label="GET_EDITED_ITEM.item.meta.fields[idx]"
                outlined
              >
              </v-text-field>
            </v-col>

            <v-divider></v-divider>
            <v-card-actions>
              <v-spacer></v-spacer>
              <v-btn
                color="primary"
                :disabled="!GET_EDITED_ITEM.valid"
                text
                @click="
                  UPDATE_ITEM({
                    item: GET_EDITED_ITEM.item.item,
                    type: GET_EDITED_ITEM.item.meta.selector,
                  })
                  dialogUpdate = false
                "
              >
                Сохранить
              </v-btn>
            </v-card-actions>
          </v-card>
        </v-dialog>
      </v-form>
      <v-form ref="addForm" v-model="GET_DEFAULT_ITEM.valid">
        <v-dialog v-model="dialogAdd" width="700">
          <v-card>
            <v-card-title class="headline grey lighten-2">
              Добавить
            </v-card-title>
            <v-col
              v-for="(obj, idx) in GET_DEFAULT_ITEM.meta.default.fields"
              :key="idx"
            >
              <v-select
                v-if="obj.key === 'unit'"
                :label="obj.label"
                autocomplete="off"
                v-model.trim.lazy="obj.value"
                :items="['kg/cm²', 'KPa', 'bar', 'MPa', 'mA']"
                :rules="GET_RULES[obj.rule]"
                outlined
              ></v-select>
              <v-select
                v-else-if="obj.key === 'type'"
                autocomplete="off"
                :label="obj.label"
                v-model.trim.lazy="obj.value"
                :items="['Манометр', 'Сафир']"
                :rules="GET_RULES[obj.rule]"
                outlined
              ></v-select>
              <v-text-field
                v-else
                autocomplete="off"
                v-model.trim.lazy="obj.value"
                :rules="GET_RULES[obj.rule]"
                :label="obj.label"
                outlined
              >
              </v-text-field>
            </v-col>
            <v-divider></v-divider>
            <v-card-actions>
              <v-spacer></v-spacer>
              <v-btn
                color="primary"
                text
                :disabled="!GET_DEFAULT_ITEM.valid"
                @click="
                  INSERT_ITEM({
                    type: GET_DEFAULT_ITEM.meta.selector,
                  })
                  dialogAdd = false
                "
              >
                Сохранить
              </v-btn>
            </v-card-actions>
          </v-card>
        </v-dialog>
      </v-form>
    </div>
    <v-tabs centered icons-and-text v-model.trim="tab">
      <v-tab
        v-for="(category, index) in GET_ALL_DATA"
        v-bind:tab="tab"
        :key="index"
      >
        {{ category.meta.name }}
        <v-icon>{{ category.meta.icon }}</v-icon>
      </v-tab>
      <v-tabs-items v-model.trim="tab">
        <v-tab-item v-for="(category, index) in GET_ALL_DATA" :key="index">
          <v-row justify="center" align="center" class="mt-3">
            <v-col class="col-12 col-md-10 ma-5">
              <v-col class="pa-auto">
                <v-btn
                  large
                  @click="
                    SET_SELECTOR(category.meta.selector)
                    dialogAdd = true
                  "
                  color="primary"
                >
                  <v-icon class="mr-2">
                    mdi-plus
                  </v-icon>
                  Добавить
                </v-btn>
              </v-col>
              <v-card class="pa-8" elevation="10">
                <v-simple-table>
                  <template v-slot:default>
                    <thead>
                      <tr>
                        <th
                          class="text-h6"
                          v-for="(field, index) in category.meta.fields"
                          :key="index"
                        >
                          {{ field }}
                        </th>
                        <th class="text-end text-h6">
                          Действия
                        </th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr
                        v-for="(item, index) in category.data"
                        :key="item.id"
                        :category="category"
                      >
                        <td v-for="(value, key) in item" :key="key">
                          {{ key === "id" ? index + 1 : value }}
                        </td>
                        <td class="text-end">
                          <v-btn
                            icon
                            large
                            @click="
                              SET_SELECTOR(category.meta.selector)
                              SET_EDITED_ITEM({
                                item: item,
                                meta: category.meta,
                              })
                              dialogUpdate = true
                            "
                          >
                            <v-icon>
                              mdi-pencil
                            </v-icon>
                          </v-btn>
                          <v-btn
                            icon
                            large
                            @click="
                              DELETE_ITEM({
                                item: item,
                                type: category.meta.selector,
                              })
                            "
                          >
                            <v-icon>
                              mdi-delete
                            </v-icon>
                          </v-btn>
                        </td>
                      </tr>
                    </tbody>
                  </template>
                </v-simple-table>
              </v-card>
            </v-col>
          </v-row>
        </v-tab-item>
      </v-tabs-items>
    </v-tabs>
  </v-container>
</template>

<script>
import { mapGetters, mapActions } from "vuex"

export default {
  mounted() {
    this.LOAD_ALL_DATA()
  },
  data() {
    return {
      dialogUpdate: false,
      dialogAdd: false,
      addValid: false,
      editValid: false,
      tab: null,
    }
  },

  watch: {
    dialogUpdate() {
      this.$refs.updateForm.validate()
    },
    dialogAdd() {
      this.$refs.addForm.reset()
      this.$refs.addForm.validate()
    },
  },

  methods: {
    ...mapActions([
      "LOAD_ALL_DATA",
      "UPDATE_ITEM",
      "INSERT_ITEM",
      "SET_SELECTOR",
      "SET_EDITED_ITEM",
      "DELETE_ITEM",
    ]),
  },

  computed: {
    ...mapGetters([
      "GET_ALL_DATA",
      "GET_DEFAULT_ITEM",
      "GET_EDITED_ITEM",
      "GET_RULES",
    ]),
  },
}
</script>
<style scoped></style>
