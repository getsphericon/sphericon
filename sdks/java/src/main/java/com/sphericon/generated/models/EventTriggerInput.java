package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * A Trigger that enrolls a Contact on an Event (ADR 0133), as a request writes it
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EventTriggerInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EventTriggerInput} and sets the default values.
     */
    public EventTriggerInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setCooldownHours(1);
        this.setEntryPolicy(EntryPolicy.forValue("once"));
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EventTriggerInput}
     */
    @jakarta.annotation.Nonnull
    public static EventTriggerInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new EventTriggerInput();
    }
    /**
     * Gets the action property value. The Event action that enrolls (e.g. &quot;contact.created&quot;, &quot;email.opened&quot;, &quot;order.completed&quot;).Any customer action; of the email events only opened, clicked and unsubscribed.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getAction() {
        return this.backingStore.get("action");
    }
    /**
     * Gets the backingStore property value. Stores model information.
     * @return a {@link BackingStore}
     */
    @jakarta.annotation.Nonnull
    public BackingStore getBackingStore() {
        return this.backingStore;
    }
    /**
     * Gets the cooldownHours property value. Under `again`, the least time in hours from the beginning of a contact&apos;s previous enrollmentto the next, at least one; omitted is one
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getCooldownHours() {
        return this.backingStore.get("cooldownHours");
    }
    /**
     * Gets the enrollmentKey property value. The Enrollment key (ADR 0165): the name of a property of the triggering Event, such as`order_id`, by whose value a contact may have several active enrollments at once, one pervalue; a property name, checked for form only, and trimmed. Omitted or blank, a contact has oneactive enrollment.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getEnrollmentKey() {
        return this.backingStore.get("enrollmentKey");
    }
    /**
     * Gets the entryPolicy property value. Whether a contact enrolls again, after its previous enrollment ended, on a later Event or arule&apos;s enroll action; omitted is `once`
     * @return a {@link EntryPolicy}
     */
    @jakarta.annotation.Nullable
    public EntryPolicy getEntryPolicy() {
        return this.backingStore.get("entryPolicy");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(6);
        deserializerMap.put("action", (n) -> { this.setAction(n.getStringValue()); });
        deserializerMap.put("cooldownHours", (n) -> { this.setCooldownHours(n.getIntegerValue()); });
        deserializerMap.put("enrollmentKey", (n) -> { this.setEnrollmentKey(n.getStringValue()); });
        deserializerMap.put("entryPolicy", (n) -> { this.setEntryPolicy(n.getEnumValue(EntryPolicy::forValue)); });
        deserializerMap.put("filter", (n) -> { this.setFilter(n.getObjectValue(EventFilterInput::createFromDiscriminatorValue)); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(EventTriggerInputKind::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the filter property value. The tests of the Event&apos;s own properties it must pass; omitted, every Event of the actionenrolls. The `tag` of contact.tagged and contact.untagged and the `key` ofcontact.field_changed, tested by eq or neq, must name a Tag or Custom field of the Workspace. Ona message&apos;s sent, delivery and engagement Events it may name the Broadcast or Automation thatsent the message (`sentBy`).
     * @return a {@link EventFilterInput}
     */
    @jakarta.annotation.Nullable
    public EventFilterInput getFilter() {
        return this.backingStore.get("filter");
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link EventTriggerInputKind}
     */
    @jakarta.annotation.Nullable
    public EventTriggerInputKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("action", this.getAction());
        writer.writeIntegerValue("cooldownHours", this.getCooldownHours());
        writer.writeStringValue("enrollmentKey", this.getEnrollmentKey());
        writer.writeEnumValue("entryPolicy", this.getEntryPolicy());
        writer.writeObjectValue("filter", this.getFilter());
        writer.writeEnumValue("kind", this.getKind());
    }
    /**
     * Sets the action property value. The Event action that enrolls (e.g. &quot;contact.created&quot;, &quot;email.opened&quot;, &quot;order.completed&quot;).Any customer action; of the email events only opened, clicked and unsubscribed.
     * @param value Value to set for the action property.
     */
    public void setAction(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("action", value);
    }
    /**
     * Sets the backingStore property value. Stores model information.
     * @param value Value to set for the backingStore property.
     */
    public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
        Objects.requireNonNull(value);
        this.backingStore = value;
    }
    /**
     * Sets the cooldownHours property value. Under `again`, the least time in hours from the beginning of a contact&apos;s previous enrollmentto the next, at least one; omitted is one
     * @param value Value to set for the cooldownHours property.
     */
    public void setCooldownHours(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("cooldownHours", value);
    }
    /**
     * Sets the enrollmentKey property value. The Enrollment key (ADR 0165): the name of a property of the triggering Event, such as`order_id`, by whose value a contact may have several active enrollments at once, one pervalue; a property name, checked for form only, and trimmed. Omitted or blank, a contact has oneactive enrollment.
     * @param value Value to set for the enrollmentKey property.
     */
    public void setEnrollmentKey(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("enrollmentKey", value);
    }
    /**
     * Sets the entryPolicy property value. Whether a contact enrolls again, after its previous enrollment ended, on a later Event or arule&apos;s enroll action; omitted is `once`
     * @param value Value to set for the entryPolicy property.
     */
    public void setEntryPolicy(@jakarta.annotation.Nullable final EntryPolicy value) {
        this.backingStore.set("entryPolicy", value);
    }
    /**
     * Sets the filter property value. The tests of the Event&apos;s own properties it must pass; omitted, every Event of the actionenrolls. The `tag` of contact.tagged and contact.untagged and the `key` ofcontact.field_changed, tested by eq or neq, must name a Tag or Custom field of the Workspace. Ona message&apos;s sent, delivery and engagement Events it may name the Broadcast or Automation thatsent the message (`sentBy`).
     * @param value Value to set for the filter property.
     */
    public void setFilter(@jakarta.annotation.Nullable final EventFilterInput value) {
        this.backingStore.set("filter", value);
    }
    /**
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final EventTriggerInputKind value) {
        this.backingStore.set("kind", value);
    }
}
