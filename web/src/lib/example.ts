export const sendExample = () => `curl -X POST ${location.origin}/v1/messages \\
  -H "Authorization: Bearer $KEY" \\
  -H "Content-Type: application/json" \\
  -d '{
    "to": "ada@example.test",
    "type": "order_confirmation",
    "subject": "We got your order",
    "html": "<p>Thanks, Ada.</p>"
  }'`;

export const contactExample = () => `curl -X PUT ${location.origin}/v1/contacts/usr_1042 \\
  -H "Authorization: Bearer $KEY" \\
  -H "Content-Type: application/json" \\
  -d '{
    "email": "ada@example.test",
    "locale": "en",
    "attributes": { "plan": "pro" }
  }'`;

export const objectExample = (
  type: string,
) => `curl -X PUT ${location.origin}/v1/objects/${type}/42 \\
  -H "Authorization: Bearer $KEY" \\
  -H "Content-Type: application/json" \\
  -d '{
    "attributes": { "name": "Acme", "plan": "pro" },
    "contacts": [{ "id": "usr_1042", "attributes": { "role": "admin" } }]
  }'`;

export const eventExample = () => `curl -X POST ${location.origin}/v1/events \\
  -H "Authorization: Bearer $KEY" \\
  -H "Content-Type: application/json" \\
  -d '{
    "contact": { "id": "usr_1042" },
    "name": "order_placed",
    "data": { "total": "129.00" }
  }'`;
