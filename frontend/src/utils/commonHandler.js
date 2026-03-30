export const filterNullValues = (obj) => {
  return Object.entries(obj)
    .reduce((acc, [key, value]) => {
      if (value !== null) {
        acc[key] = value
      }
      return acc
    }, {})
}
