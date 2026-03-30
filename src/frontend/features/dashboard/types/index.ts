// [traces-to: FE-DASH-01]

export interface DashboardStats {
  total_incidents: number;
  open_incidents: number;
  in_progress_incidents: number;
  resolved_incidents: number;
  closed_incidents: number;
  overdue_incidents: number;
}

export interface SLAComplianceStats {
  total_sla_policies: number;
  response_met: number;
  response_breached: number;
  resolution_met: number;
  resolution_breached: number;
  compliance_percentage: number;
}

export interface IncidentsByPriorityItem {
  priority: 'critical' | 'high' | 'medium' | 'low';
  count: number;
}

export interface IncidentsByStatusItem {
  status: string;
  count: number;
}

export interface RecentIncident {
  id: string;
  title: string;
  status: string;
  priority: string;
  assignee_name?: string;
  created_at: string;
}
