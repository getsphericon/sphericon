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
 * An Event matcher that ends an enrollment or that a Wait for event awaits (ADR 0133), as arequest writes it
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EventMatcherInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EventMatcherInput} and sets the default values.
     */
    public EventMatcherInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EventMatcherInput}
     */
    @jakarta.annotation.Nonnull
    public static EventMatcherInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new EventMatcherInput();
    }
    /**
     * Gets the action property value. The Event action (e.g. &quot;plan_downgraded&quot;, &quot;contact.tagged&quot;). Any customer action; of theemail events only opened, clicked and unsubscribed.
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
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(2);
        deserializerMap.put("action", (n) -> { this.setAction(n.getStringValue()); });
        deserializerMap.put("filter", (n) -> { this.setFilter(n.getObjectValue(EventFilterInput::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the filter property value. The tests of the Event&apos;s own properties it must pass; omitted, every Event of the actionmatches. The `tag` of contact.tagged and contact.untagged and the `key` ofcontact.field_changed, tested by eq or neq, must name a Tag or Custom field of the Workspace. Ona message&apos;s sent, delivery and engagement Events it may name the Broadcast or Automation thatsent the message (`sentBy`).
     * @return a {@link EventFilterInput}
     */
    @jakarta.annotation.Nullable
    public EventFilterInput getFilter() {
        return this.backingStore.get("filter");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("action", this.getAction());
        writer.writeObjectValue("filter", this.getFilter());
    }
    /**
     * Sets the action property value. The Event action (e.g. &quot;plan_downgraded&quot;, &quot;contact.tagged&quot;). Any customer action; of theemail events only opened, clicked and unsubscribed.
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
     * Sets the filter property value. The tests of the Event&apos;s own properties it must pass; omitted, every Event of the actionmatches. The `tag` of contact.tagged and contact.untagged and the `key` ofcontact.field_changed, tested by eq or neq, must name a Tag or Custom field of the Workspace. Ona message&apos;s sent, delivery and engagement Events it may name the Broadcast or Automation thatsent the message (`sentBy`).
     * @param value Value to set for the filter property.
     */
    public void setFilter(@jakarta.annotation.Nullable final EventFilterInput value) {
        this.backingStore.set("filter", value);
    }
}
