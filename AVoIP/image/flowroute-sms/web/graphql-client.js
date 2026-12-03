'use strict';

const graphqlClient = (() => {
  const messages = new Map();
  let newest = null;
  let cachedAccess = null;
  let accessCheckedAt = 0;
  const query = 'query Messages($before:String,$beforeId:String,$after:String,$afterId:String){messages(before:$before,beforeId:$beforeId,after:$after,afterId:$afterId){id sender recipient body receivedAt isMms direction media{id fileName mimeType} reactions{id emoji receivedAt}}}';
  const accessQuery = 'query Access{access{numbers isAdmin canDelete canSend receiveOnly adminUrl senders{number providerId providerType}}}';
  const cursor = message => ({time: message.received_at, id: message.id});
  const normalize = message => ({
    id: message.id,
    sender: message.sender,
    recipient: message.recipient,
    body: message.body,
    received_at: message.receivedAt,
    is_mms: message.isMms,
    direction: message.direction,
    media: message.media.map(item => ({id: item.id, file_name: item.fileName, mime_type: item.mimeType})),
    reactions: (message.reactions || []).map(item => ({id: item.id, emoji: item.emoji, received_at: item.receivedAt}))
  });
  async function page(variables) {
    const response = await fetch('/graphql', {
      method: 'POST',
      cache: 'no-store',
      headers: {'Content-Type': 'application/json'},
      body: JSON.stringify({query, variables})
    });
    if (!response.ok) throw Error('Unable to load messages');
    const result = await response.json();
    if (result.errors?.length || !Array.isArray(result.data?.messages)) throw Error('Unable to load messages');
    return result.data.messages.map(normalize);
  }
  async function fetchMessages(before) {
    if (before) {
      const rows = await page({before: before.get('before'), beforeId: before.get('before_id')});
      for (const row of rows) messages.set(row.id, row);
      return {ok: true, json: async () => rows};
    }
    if (!newest) {
      const rows = await page({});
      for (const row of rows) messages.set(row.id, row);
      if (rows.length) newest = cursor(rows[0]);
    } else {
      // Recheck a short window so a message replayed by the local standby
      // shortly after a newer one is still added to the cache.
      let next = {time: new Date(Date.parse(newest.time) - 5 * 60 * 1000).toISOString(), id: ''};
      for (;;) {
        const rows = await page({after: next.time, afterId: next.id});
        for (const row of rows) messages.set(row.id, row);
        if (rows.length) {
          next = cursor(rows.at(-1));
          if (Date.parse(next.time) > Date.parse(newest.time) || next.time === newest.time && next.id > newest.id) newest = next;
        }
        if (rows.length < 200) break;
      }
    }
    const rows = [...messages.values()].sort((a, b) => Date.parse(b.received_at) - Date.parse(a.received_at) || b.id.localeCompare(a.id));
    return {ok: true, json: async () => rows};
  }
  async function fetchAccess() {
    if (cachedAccess && Date.now() - accessCheckedAt < 60000) return {ok: true, json: async () => cachedAccess};
    const response = await fetch('/graphql', {method: 'POST', cache: 'no-store', headers: {'Content-Type': 'application/json'}, body: JSON.stringify({query: accessQuery})});
    if (!response.ok) throw Error('Unable to load number access');
    const result = await response.json();
    if (result.errors?.length || !result.data?.access) throw Error('Unable to load number access');
    const access = result.data.access;
    cachedAccess = {
      numbers: access.numbers,
      is_admin: access.isAdmin,
      can_delete: access.canDelete,
      can_send: access.canSend,
      receive_only: access.receiveOnly,
      admin_url: access.adminUrl,
      senders: access.senders.map(sender => ({number: sender.number, provider_id: sender.providerId, provider_type: sender.providerType}))
    };
    accessCheckedAt = Date.now();
    return {ok: true, json: async () => cachedAccess};
  }
  return {fetchMessages, fetchAccess, remove: id => messages.delete(id)};
})();
