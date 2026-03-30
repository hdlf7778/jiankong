export const areaTreeDataMapings = {
  areaFieldMappings: {
    firstLevel: 'province',
    firstLevelDeal: 'province deal',
    secondLevel: 'city',
    secondLevelDeal: 'city_deal',
    thirdLevel: 'district',
    thirdLevelDeal: 'district_deal', combinedName: 'work location',
  },
  areaValueMappings: {
    idKey: 'code',
    valueKey: 'name'
  }
}

export const certificateTreeDataMapings = {
  certificateFieldMappings: {
    firstLevel: 'name',
    firstLevelDeal: 'name deal',
    secondLevel: 'level',
    secondLevelDeal: 'level_deal',
    thirdLevel: 'subject',
    thirdLevelDeal: 'subject deal',
    combinedName: 'certificate name'
  },
  certificateValueMappings: {
    idKey: 'id',
    valueKey: 'name'
  }
}
