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
 * The Engagement tracking consent a contact upsert item carries, per Destination of the contact
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ContactEngagementTrackingInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ContactEngagementTrackingInput} and sets the default values.
     */
    public ContactEngagementTrackingInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ContactEngagementTrackingInput}
     */
    @jakarta.annotation.Nonnull
    public static ContactEngagementTrackingInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ContactEngagementTrackingInput();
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
     * Gets the email property value. The consent of the contact&apos;s email address: the item&apos;s, else the one the contact has
     * @return a {@link EngagementTrackingObservationInput}
     */
    @jakarta.annotation.Nullable
    public EngagementTrackingObservationInput getEmail() {
        return this.backingStore.get("email");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(2);
        deserializerMap.put("email", (n) -> { this.setEmail(n.getObjectValue(EngagementTrackingObservationInput::createFromDiscriminatorValue)); });
        deserializerMap.put("sms", (n) -> { this.setSms(n.getObjectValue(EngagementTrackingObservationInput::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the sms property value. The consent of the contact&apos;s phone on SMS: the item&apos;s, else the one the contact has
     * @return a {@link EngagementTrackingObservationInput}
     */
    @jakarta.annotation.Nullable
    public EngagementTrackingObservationInput getSms() {
        return this.backingStore.get("sms");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("email", this.getEmail());
        writer.writeObjectValue("sms", this.getSms());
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
     * Sets the email property value. The consent of the contact&apos;s email address: the item&apos;s, else the one the contact has
     * @param value Value to set for the email property.
     */
    public void setEmail(@jakarta.annotation.Nullable final EngagementTrackingObservationInput value) {
        this.backingStore.set("email", value);
    }
    /**
     * Sets the sms property value. The consent of the contact&apos;s phone on SMS: the item&apos;s, else the one the contact has
     * @param value Value to set for the sms property.
     */
    public void setSms(@jakarta.annotation.Nullable final EngagementTrackingObservationInput value) {
        this.backingStore.set("sms", value);
    }
}
