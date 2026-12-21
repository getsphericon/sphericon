// The Custom field models /site and /api show and take the same way.

namespace Sphericon;

/** A Custom field's value type */
enum CustomFieldType {
  string,
  number,
  bool,
  datetime,
}

/** Request body for updating a custom field: its key never changes */
@example(#{ name: "Subscription plan" })
model UpdateCustomFieldInput {
  /** Display name */
  name?: Name;

  /** Value type. Stored values are not rewritten: the leaves of the new type read them as they are */
  type?: CustomFieldType;
}

/** How many Contacts a candidate type for a Custom field does not read */
@example(#{ count: 12 })
model CustomFieldUnreadCount {
  /** The Workspace's Contacts whose stored value for the field the candidate type does not read: a number is read by a JSON number only, a boolean by a JSON boolean, text by a string, a datetime by a string in an ISO form. A missing key and a JSON null are no value and are not counted */
  count: int32;
}
