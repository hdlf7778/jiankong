import service from '@/utils/request'

export const getKeywordList = (data) => {
    return service({
        url: '/adoptWord/list',
        method: 'post',
        data
    })
}

export const addWord = (data) => {
    return service({
        url: '/adoptWord/addWord',
        method: 'post',
        data
    })
}

export const editWord = (data) => {
    return service({
        url: '/adoptWord/editWord',
        method: 'post',
        data
    })
}

export const delWord = (data) => {
    return service({
        url: '/adoptWord/delWord',
        method: 'post',
        data
    })
}

export const listorder = (data) => {
    return service({
        url: '/adoptWord/listorder',
        method: 'post',
        data
    })
}