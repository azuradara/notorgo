export interface ObjectType {
  name: string;
  label: string;
  icon: string;
  attributes: string[];
  relationship_attributes: string[];
}

export interface ObjectRef {
  type: string;
  id: string;
}

export interface SavedObject extends ObjectRef {
  attributes: Record<string, unknown>;
  created_at: string;
  updated_at: string;
}

export interface RelatedObject extends SavedObject {
  relationship: Record<string, unknown>;
}

export interface RelatedContact {
  id: string;
  email: string | null;
  attributes: Record<string, unknown>;
  created_at: string;
}
