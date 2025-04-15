// 定义后端接口返回数据的类型
interface ApiResult {
  code: number;
  msg?: string;
  data?: any;
}

interface IReqPagerData {
  page: number;
  pageSize: number;
  search?: string;
  wheres?: any;
}

interface IRespPagerData<T> {
  total: number;
  list: T[];
}
