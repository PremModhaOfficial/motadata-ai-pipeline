// [traces-to: FE-FND-07.1, FE-FND-07.2]

export interface Tenant {
  id: string;
  name: string;
  slug: string;
}

export interface AccountSettings {
  id: string;
  tenant_id: string;
  company_name: string;
  logo_url?: string;
  favicon_url?: string;
  primary_color?: string;
  secondary_color?: string;
  timezone: string;
  date_format: string;
  locale: string;
  updated_at: string;
}
