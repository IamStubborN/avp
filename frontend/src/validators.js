import { required } from "vee-validate/dist/rules"
import { extend, setInteractionMode } from "vee-validate"

setInteractionMode("aggressive")

extend("required", {
  ...required,
  message: "{_field_} обязательное поле",
})

extend("between", {
  validate: (value, { min, max } = {}) =>
    Number(min) <= parseFloat(value) && Number(max) >= parseFloat(value),
  params: ["min", "max"],
  message: "{_field_}: значение быть в пределах {min} - {max}",
})
