import service from '@/utils/request'

export const getKeywordList = (data) => {
    return service({
        url: '/keyword/getKeywordList',
        method: 'post',
        data
    })
}

export const saveKeyword = (data) => {
    return service({
        url: '/keyword/saveKeyword',
        method: 'post',
        data
    })
}

export const deleteKeyword = (data) => {
    return service({
        url: '/keyword/deleteKeyword?id='+data,
        method: 'get'
    })
}

export const getKeywordByCat = (data) => {
    return service({
        url: '/keyword/getKeywordByCat',
        method: 'post',
        data
    })
}