import service from '@/utils/request'

export const editArea = (data) => {
    return service({
        url: '/area/editArea',
        method: 'post',
        data
    })
}

export const delArea = (data) => {
    return service({
        url: '/area/delArea?areaid='+data,
        method: 'get'
    })
}

export const addArea = (data) => {
    return service({
        url: '/area/addArea',
        method: 'post',
        data
    })
}

export const getAll = () => {
    return service({
        url: '/area/getAll',
        method: 'get'
    })
}

export const getProvinceList = () => {
    return service({
        url: '/area/getProvince',
        method: 'get'
    })
}

export const getCityList = (data) => {
    return service({
        url: '/area/getCity?areaid='+data,
        method: 'get'
    })
}