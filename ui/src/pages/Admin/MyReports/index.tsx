import React, { FC, useState } from 'react';
import { Table, Card, Nav } from 'react-bootstrap';

import {
  useAdminReports,
  useHotQuestions,
  useTopUsers,
  useTopResponders,
  useTopUsersAccepted,
  useTopTags,
} from '@/services/admin/my_reports';

// 1. Move sub-components ABOVE the main component to fix 'use-before-define'
const StatsTable = ({ data, isLoading }) => {
  if (isLoading) {
    return <div>Loading stats...</div>;
  }
  return (
    <Table striped bordered hover>
      <thead>
        <tr>
          <th>Metric</th>
          <th>Count</th>
        </tr>
      </thead>
      <tbody>
        {data.map((item) => (
          <tr key={item.label}>
            <td>{item.label}</td>
            <td>{item.count}</td>
          </tr>
        ))}
      </tbody>
    </Table>
  );
};

const HotQuestionsTable = ({ data, isLoading }) => {
  if (isLoading) {
    return <div>Loading hot questions...</div>;
  }
  return (
    <Table striped bordered hover>
      <thead>
        <tr>
          <th>Title</th>
          <th>Views</th>
          <th>Answers</th>
          <th>Votes</th>
          <th>Score</th>
        </tr>
      </thead>
      <tbody>
        {data.map((item) => (
          <tr key={item.title}>
            <td>{item.title}</td>
            <td>{item.view_count}</td>
            <td>{item.answer_count}</td>
            <td>{item.vote_count}</td>
            <td>{item.hot_score?.toFixed(2)}</td>
          </tr>
        ))}
      </tbody>
    </Table>
  );
};

const TopUsersTable = ({ data, isLoading }) => {
  if (isLoading) {
    return <div>Loading top users...</div>;
  }
  return (
    <Table striped bordered hover>
      <thead>
        <tr>
          <th>Username</th>
          <th>Daily</th>
          <th>Weekly</th>
          <th>Monthly </th>
          <th>Total</th>
        </tr>
      </thead>
      <tbody>
        {data.map((item) => (
          <tr key={item.username}>
            <td>{item.username}</td>
            <td>{item.daily}</td>
            <td>{item.weekly}</td>
            <td>{item.monthly}</td>
            <td>{item.total}</td>
          </tr>
        ))}
      </tbody>
    </Table>
  );
};

const TopRespondersTable = ({ data, isLoading }) => {
  if (isLoading) {
    return <div>Loading top responders...</div>;
  }
  return (
    <Table striped bordered hover>
      <thead>
        <tr>
          <th>Username</th>
          <th>Daily</th>
          <th>Weekly</th>
          <th>Monthly </th>
          <th>Total</th>
        </tr>
      </thead>
      <tbody>
        {data.map((item) => (
          <tr key={item.username}>
            <td>{item.username}</td>
            <td>{item.daily}</td>
            <td>{item.weekly}</td>
            <td>{item.monthly}</td>
            <td>{item.total}</td>
          </tr>
        ))}
      </tbody>
    </Table>
  );
};

const TopUsersAcceptedTable = ({ data, isLoading }) => {
  if (isLoading) {
    return <div>Loading top users accepted...</div>;
  }
  return (
    <Table striped bordered hover>
      <thead>
        <tr>
          <th>Username</th>
          <th>Weekly</th>
          <th>Monthly </th>
          <th>Total</th>
        </tr>
      </thead>
      <tbody>
        {data.map((item) => (
          <tr key={item.username}>
            <td>{item.username}</td>
            <td>{item.weekly}</td>
            <td>{item.monthly}</td>
            <td>{item.total}</td>
          </tr>
        ))}
      </tbody>
    </Table>
  );
};

const TopTagsTable = ({ data, isLoading }) => {
  if (isLoading) {
    return <div>Loading top tags...</div>;
  }
  return (
    <Table striped bordered hover className="table-sm">
      <thead>
        <tr className="text-center">
          <th>Tag Name</th>
          <th>Questions Count</th>
        </tr>
      </thead>
      <tbody className="text-left">
        {data.map((item) => (
          <tr key={item.tag_name}>
            <td>{item.tag_name}</td>
            <td>{item.question_count}</td>
          </tr>
        ))}
      </tbody>
    </Table>
  );
};

// 2. Main component comes last
const MyReports: FC = () => {
  const [activeTab, setActiveTab] = useState('general');
  const stats = useAdminReports();
  const hot = useHotQuestions();
  const topUsers = useTopUsers();
  const topResponders = useTopResponders();
  const topUsersAccepted = useTopUsersAccepted();
  const topTags = useTopTags();

  // Helper to render the correct table based on activeTab
  const renderContent = () => {
    switch (activeTab) {
      case 'general':
        return <StatsTable data={stats.data} isLoading={stats.isLoading} />;
      case 'hot':
        return <HotQuestionsTable data={hot.data} isLoading={hot.isLoading} />;
      case 'top-users':
        return (
          <TopUsersTable data={topUsers.data} isLoading={topUsers.isLoading} />
        );
      case 'top-responders':
        return (
          <TopRespondersTable
            data={topResponders.data}
            isLoading={topResponders.isLoading}
          />
        );
      case 'top-users-accepted':
        return (
          <TopUsersAcceptedTable
            data={topUsersAccepted.data}
            isLoading={topUsersAccepted.isLoading}
          />
        );
      case 'top-tags':
        return (
          <TopTagsTable data={topTags.data} isLoading={topTags.isLoading} />
        );
      default:
        return null;
    }
  };

  return (
    <div className="container-fluid p-3">
      <Card className="shadow-sm">
        <Card.Header className="bg-white">
          <Nav
            variant="tabs"
            activeKey={activeTab}
            onSelect={(k) => setActiveTab(k || 'general')}>
            <Nav.Item>
              <Nav.Link eventKey="general">General Stats</Nav.Link>
            </Nav.Item>
            <Nav.Item>
              <Nav.Link eventKey="hot">🔥 Hot Questions</Nav.Link>
            </Nav.Item>
            <Nav.Item>
              <Nav.Link eventKey="top-users">🏆 Top Users</Nav.Link>
            </Nav.Item>
            <Nav.Item>
              <Nav.Link eventKey="top-responders">💡 Top Responders</Nav.Link>
            </Nav.Item>
            <Nav.Item>
              <Nav.Link eventKey="top-users-accepted">
                ✅ Top Users (Accepted)
              </Nav.Link>
            </Nav.Item>
            <Nav.Item>
              <Nav.Link eventKey="top-tags">🏷️ Top Tags</Nav.Link>
            </Nav.Item>
          </Nav>
        </Card.Header>
        <Card.Body>{renderContent()}</Card.Body>
      </Card>
    </div>
  );
};

export default MyReports;
