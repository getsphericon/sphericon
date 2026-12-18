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
 * A count of how many times a Contact performed an Event action, over all time or within thelast `withinDays` days, of the Events that pass its `filter` (ADR 0153). Performed is atLeast 1,not performed is atMost 0; &quot;exactly&quot; is a group of both. Engagement Events made by software(machine opens and clicks) are not counted. All time is every Event the Contact ever recorded(ADR 0215).
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EventLeaf implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EventLeaf} and sets the default values.
     */
    public EventLeaf() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EventLeaf}
     */
    @jakarta.annotation.Nonnull
    public static EventLeaf createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new EventLeaf();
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
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(6);
        deserializerMap.put("filter", (n) -> { this.setFilter(n.getObjectValue(EventFilter::createFromDiscriminatorValue)); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(EventLeafKind::forValue)); });
        deserializerMap.put("operator", (n) -> { this.setOperator(n.getEnumValue(EventCountOperator::forValue)); });
        deserializerMap.put("selection", (n) -> { this.setSelection(n.getObjectValue(EventCountSelection::createFromDiscriminatorValue)); });
        deserializerMap.put("times", (n) -> { this.setTimes(n.getIntegerValue()); });
        deserializerMap.put("withinDays", (n) -> { this.setWithinDays(n.getIntegerValue()); });
        return deserializerMap;
    }
    /**
     * Gets the filter property value. Count only the Events whose properties pass these tests, as an Event matcher&apos;s filter does;absent, every Event of the action counts. On a message&apos;s sent, delivery and engagement Eventsit may name the Broadcast or Automation that sent the message (`sentBy`). The `tag` ofcontact.tagged and contact.untagged and the `customFieldKey` of contact.field_changed, tested by eq or neq,name a Tag or Custom field, which is then kept from removal while the Condition names it.
     * @return a {@link EventFilter}
     */
    @jakarta.annotation.Nullable
    public EventFilter getFilter() {
        return this.backingStore.get("filter");
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link EventLeafKind}
     */
    @jakarta.annotation.Nullable
    public EventLeafKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the operator property value. How the count is bounded
     * @return a {@link EventCountOperator}
     */
    @jakarta.annotation.Nullable
    public EventCountOperator getOperator() {
        return this.backingStore.get("operator");
    }
    /**
     * Gets the selection property value. The Event action and applicable Channels counted
     * @return a {@link EventCountSelection}
     */
    @jakarta.annotation.Nullable
    public EventCountSelection getSelection() {
        return this.backingStore.get("selection");
    }
    /**
     * Gets the times property value. The bound: atLeast takes 1 or more, atMost 0 or more
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getTimes() {
        return this.backingStore.get("times");
    }
    /**
     * Gets the withinDays property value. Count only the Events of the last this many days; absent counts all time
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getWithinDays() {
        return this.backingStore.get("withinDays");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("filter", this.getFilter());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeEnumValue("operator", this.getOperator());
        writer.writeObjectValue("selection", this.getSelection());
        writer.writeIntegerValue("times", this.getTimes());
        writer.writeIntegerValue("withinDays", this.getWithinDays());
        writer.writeAdditionalData(this.getAdditionalData());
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
     * Sets the filter property value. Count only the Events whose properties pass these tests, as an Event matcher&apos;s filter does;absent, every Event of the action counts. On a message&apos;s sent, delivery and engagement Eventsit may name the Broadcast or Automation that sent the message (`sentBy`). The `tag` ofcontact.tagged and contact.untagged and the `customFieldKey` of contact.field_changed, tested by eq or neq,name a Tag or Custom field, which is then kept from removal while the Condition names it.
     * @param value Value to set for the filter property.
     */
    public void setFilter(@jakarta.annotation.Nullable final EventFilter value) {
        this.backingStore.set("filter", value);
    }
    /**
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final EventLeafKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the operator property value. How the count is bounded
     * @param value Value to set for the operator property.
     */
    public void setOperator(@jakarta.annotation.Nullable final EventCountOperator value) {
        this.backingStore.set("operator", value);
    }
    /**
     * Sets the selection property value. The Event action and applicable Channels counted
     * @param value Value to set for the selection property.
     */
    public void setSelection(@jakarta.annotation.Nullable final EventCountSelection value) {
        this.backingStore.set("selection", value);
    }
    /**
     * Sets the times property value. The bound: atLeast takes 1 or more, atMost 0 or more
     * @param value Value to set for the times property.
     */
    public void setTimes(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("times", value);
    }
    /**
     * Sets the withinDays property value. Count only the Events of the last this many days; absent counts all time
     * @param value Value to set for the withinDays property.
     */
    public void setWithinDays(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("withinDays", value);
    }
}
