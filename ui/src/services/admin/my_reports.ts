import useSWR from 'swr';

import request from '@/utils/request';

export const useAdminReports = () => {
  const apiUrl = '/answer/admin/api/data/reports';
  const { data, error, mutate } = useSWR<any, Error>(apiUrl, (url) =>
    request.get(url),
  );

  return {
    data: data?.list || [],
    isLoading: !data && !error,
    error,
    refresh: mutate,
  };
};

export const useHotQuestions = () => {
  const apiUrl = '/answer/admin/api/data/reports/hot';
  const { data, error } = useSWR<any, Error>(apiUrl, (url) => request.get(url));

  return {
    data: data?.list || [],
    isLoading: !data && !error,
    error,
  };
};

export const useTopUsers = () => {
  const apiUrl = '/answer/admin/api/data/reports/top-users';
  const { data, error } = useSWR<any, Error>(apiUrl, (url) => request.get(url));

  return {
    data: data?.list || [],
    isLoading: !data && !error,
    error,
  };
};

export const useTopResponders = () => {
  const apiUrl = '/answer/admin/api/data/reports/top-responders';
  const { data, error } = useSWR<any, Error>(apiUrl, (url) => request.get(url));

  return {
    data: data?.list || [],
    isLoading: !data && !error,
    error,
  };
};

export const useTopUsersAccepted = () => {
  const apiUrl = '/answer/admin/api/data/reports/top-users-accepted';
  const { data, error } = useSWR<any, Error>(apiUrl, (url) => request.get(url));

  return {
    data: data?.list || [],
    isLoading: !data && !error,
    error,
  };
};

export const useTopTags = () => {
  const apiUrl = '/answer/admin/api/data/reports/top-tags';
  const { data, error } = useSWR<any, Error>(apiUrl, (url) => request.get(url));

  return {
    data: data?.list || [],
    isLoading: !data && !error,
    error,
  };
};
