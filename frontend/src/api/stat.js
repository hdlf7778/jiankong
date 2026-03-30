import service from '@/utils/request'

export const getTimeStat = (data) => {
    return service({
        url: '/stat/getTimeStat',
        method: 'post',
        data
    })
}

export const getCountStat = (data) => {
    return service({
        url: '/stat/getCountStat',
        method: 'post',
        data
    })
}