<template>
  <v-select
    :label="item.label"
    :placeholder="item.placeholder"
    v-model="item.value"
    :items="item.list"
    :rules="[v => !!v || `${item.label} обязательное поле`]"
    outlined
  ></v-select>
</template>

<script>
export default {
  props: {
    item: {
      value: String,
      placeholder: String,
      list: Array,
      label: String,
    },
  },
}
</script>

<style scoped></style>
