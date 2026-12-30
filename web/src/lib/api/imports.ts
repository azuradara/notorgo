export interface ImportColumn {
  name: string;
  attribute: string;
  type: string;
  detected: string;
  samples: string[];
}

export interface Import {
  id: string;
  filename: string;
  status: "uploaded" | "checking" | "checked" | "importing" | "finished" | "failed";
  columns: ImportColumn[];
  segment: string | null;
  create: boolean;
  total: number;
  done: number;
  created: number;
  updated: number;
  refused: number;
  error: string | null;
  has_file: boolean;
  created_at: string;
  finished_at: string | null;
}

export interface ImportDetails extends Import {
  reasons: { reason: string; rows: number }[];
}
