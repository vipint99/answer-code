import useSWR from 'swr';

import request from '@/utils/request'; // Use the project's internal requester

export const useAdminReports = () => {
  const apiUrl = '/answer/admin/api/data/reports';

  const { data, error, mutate } = useSWR<any, Error>(apiUrl, (url) =>
    request.get(url),
  );
  console.log('SWR Data Fetch Attempt:', { url: apiUrl, data, error });

  return {
    // Dig all the way to the list array
    data: data?.list || [],
    isLoading: !data && !error,
    error,
    refresh: mutate,
  };
};
