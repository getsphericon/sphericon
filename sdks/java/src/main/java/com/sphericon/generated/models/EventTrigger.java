package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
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
 * A Trigger that enrolls a Contact on an Event (ADR 0133): its action, and an optional filter onthat Event&apos;s own properties, so `order.completed` where `status` is `paid` starts on paid ordersonly. An Event that fails the filter is no entry: it enrolls no one and is not a skipped entry.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EventTrigger implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EventTrigger} and sets the default values.
     */
    public EventTrigger() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EventTrigger}
     */
    @jakarta.annotation.Nonnull
    public static EventTrigger createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new EventTrigger();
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
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return a {@link Map<String, Object>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, Object> getAdditionalData() {
        Map<String, Object> value = this.backingStore.get("additionalData");
        if(value == null) {
            value = new HashMap<>();
            this.setAdditionalData(value);
        }
        return value;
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
     * Gets the cooldownHours property value. Under `again`, the least time in hours from the beginning of a contact&apos;s previous enrollmentto the next; an entry sooner is skipped as `cooldown`
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getCooldownHours() {
        return this.backingStore.get("cooldownHours");
    }
    /**
     * Gets the enrollmentKey property value. The Enrollment key (ADR 0165): a property of the triggering Event, such as `order_id`, bywhose value a contact may have several active enrollments at once, one per value; the entrypolicy and the cooldown count per value. An Event without the property enrolls no one and isskipped as `no_enrollment_key`; a contact has at most 10 active enrollments and 10 begun in aday, past which an entry is skipped as `enrollment_ceiling`. An exit or goal Event carrying theproperty ends only the enrollment of its value. Empty, a contact has one active enrollment.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getEnrollmentKey() {
        return this.backingStore.get("enrollmentKey");
    }
    /**
     * Gets the entryPolicy property value. Whether a contact enrolls again, after its previous enrollment ended, on a later Event or arule&apos;s enroll action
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
        deserializerMap.put("filter", (n) -> { this.setFilter(n.getObjectValue(EventFilter::createFromDiscriminatorValue)); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(EventTriggerKind::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the filter property value. The tests of the Event&apos;s own properties it must pass; absent, every Event of the actionenrolls. The `tag` of contact.tagged and contact.untagged and the `key` ofcontact.field_changed, tested by eq or neq, must name a Tag or Custom field of the Workspace. Ona message&apos;s sent, delivery and engagement Events it may name the Broadcast or Automation thatsent the message (`sentBy`).
     * @return a {@link EventFilter}
     */
    @jakarta.annotation.Nullable
    public EventFilter getFilter() {
        return this.backingStore.get("filter");
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link EventTriggerKind}
     */
    @jakarta.annotation.Nullable
    public EventTriggerKind getKind() {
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
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the action property value. The Event action that enrolls (e.g. &quot;contact.created&quot;, &quot;email.opened&quot;, &quot;order.completed&quot;).Any customer action; of the email events only opened, clicked and unsubscribed.
     * @param value Value to set for the action property.
     */
    public void setAction(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("action", value);
    }
    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param value Value to set for the AdditionalData property.
     */
    public void setAdditionalData(@jakarta.annotation.Nullable final Map<String, Object> value) {
        this.backingStore.set("additionalData", value);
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
     * Sets the cooldownHours property value. Under `again`, the least time in hours from the beginning of a contact&apos;s previous enrollmentto the next; an entry sooner is skipped as `cooldown`
     * @param value Value to set for the cooldownHours property.
     */
    public void setCooldownHours(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("cooldownHours", value);
    }
    /**
     * Sets the enrollmentKey property value. The Enrollment key (ADR 0165): a property of the triggering Event, such as `order_id`, bywhose value a contact may have several active enrollments at once, one per value; the entrypolicy and the cooldown count per value. An Event without the property enrolls no one and isskipped as `no_enrollment_key`; a contact has at most 10 active enrollments and 10 begun in aday, past which an entry is skipped as `enrollment_ceiling`. An exit or goal Event carrying theproperty ends only the enrollment of its value. Empty, a contact has one active enrollment.
     * @param value Value to set for the enrollmentKey property.
     */
    public void setEnrollmentKey(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("enrollmentKey", value);
    }
    /**
     * Sets the entryPolicy property value. Whether a contact enrolls again, after its previous enrollment ended, on a later Event or arule&apos;s enroll action
     * @param value Value to set for the entryPolicy property.
     */
    public void setEntryPolicy(@jakarta.annotation.Nullable final EntryPolicy value) {
        this.backingStore.set("entryPolicy", value);
    }
    /**
     * Sets the filter property value. The tests of the Event&apos;s own properties it must pass; absent, every Event of the actionenrolls. The `tag` of contact.tagged and contact.untagged and the `key` ofcontact.field_changed, tested by eq or neq, must name a Tag or Custom field of the Workspace. Ona message&apos;s sent, delivery and engagement Events it may name the Broadcast or Automation thatsent the message (`sentBy`).
     * @param value Value to set for the filter property.
     */
    public void setFilter(@jakarta.annotation.Nullable final EventFilter value) {
        this.backingStore.set("filter", value);
    }
    /**
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final EventTriggerKind value) {
        this.backingStore.set("kind", value);
    }
}
