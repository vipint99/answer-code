import React, { FC, useEffect } from 'react';
import { Table, Card } from 'react-bootstrap';

import { useAdminReports } from '@/services/admin/my_reports';

const MyReports: FC = () => {
  console.log('1. Component is starting to render...');

  const { data, isLoading, error } = useAdminReports();

  console.log('2. SWR Hook executed. State:', { data, isLoading, error });

  useEffect(() => {
    console.log('3. Component mounted (useEffect)');
  }, []);

  if (error) {
    console.log('Error detected:', error);
    return <div>Error loading data: {error.message}</div>;
  }

  return (
    <div className="container-fluid">
      <Card>
        <Card.Header>Customized Reports</Card.Header>
        <Card.Body>
          {isLoading ? (
            <div>Fetching live metrics... (Check Console)</div>
          ) : (
            <Table striped bordered hover>
              <thead>
                <tr>
                  <th>Metric Label</th>
                  <th>Count</th>
                </tr>
              </thead>
              <tbody>
                {data?.map((item) => (
                  <tr key={item.label}>
                    <td>{item.label}</td>
                    <td>{item.count}</td>
                  </tr>
                ))}
              </tbody>
            </Table>
          )}
        </Card.Body>
      </Card>
    </div>
  );
};

export default MyReports;
