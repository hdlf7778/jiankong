import service from '@/utils/request'

export const getYearsList = () => {
    return service({
        url: '/years/list',
        method: 'get'
    })
}

export const addYear = (data) => {
    return service({
        url: '/years/add',
        method: 'post',
        data
    })
}

export const editYear = (data) => {
    return service({
        url: '/years/edit',
        method: 'put',
        data
    })
}

export const isExistName = (data) => {
    return service({
        url: '/years/isExistName?name='+data,
        method: 'get'
    })
}