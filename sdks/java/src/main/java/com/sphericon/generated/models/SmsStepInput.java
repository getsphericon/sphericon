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
import java.util.UUID;
/**
 * A Step that sends an SMS, as a request writes it
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SmsStepInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SmsStepInput} and sets the default values.
     */
    public SmsStepInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SmsStepInput}
     */
    @jakarta.annotation.Nonnull
    public static SmsStepInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new SmsStepInput();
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(5);
        deserializerMap.put("id", (n) -> { this.setId(n.getUUIDValue()); });
        deserializerMap.put("integrationId", (n) -> { this.setIntegrationId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("linkTracking", (n) -> { this.setLinkTracking(n.getBooleanValue()); });
        deserializerMap.put("text", (n) -> { this.setText(n.getStringValue()); });
        deserializerMap.put("type", (n) -> { this.setType(n.getEnumValue(SmsStepInputType::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the id property value. The Step&apos;s id; omitted, the Step is given one
     * @return a {@link UUID}
     */
    @jakarta.annotation.Nullable
    public UUID getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the integrationId property value. The Integration the Step sends through, of the SMS Channel; null or omitted is the Channel&apos;s default
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getIntegrationId() {
        return this.backingStore.get("integrationId");
    }
    /**
     * Gets the linkTracking property value. Whether the links of the text go out as short tracked links (ADR 0083). On when omitted.
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getLinkTracking() {
        return this.backingStore.get("linkTracking");
    }
    /**
     * Gets the text property value. The text, as on a stored SMS Step: each http(s) link a short tracked link on the Tracking domain unless `linkTracking` is false; the save refuses a text over the part limit, its links counted as short links.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getText() {
        return this.backingStore.get("text");
    }
    /**
     * Gets the type property value. The type property
     * @return a {@link SmsStepInputType}
     */
    @jakarta.annotation.Nullable
    public SmsStepInputType getType() {
        return this.backingStore.get("type");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeUUIDValue("id", this.getId());
        writer.writeObjectValue("integrationId", this.getIntegrationId());
        writer.writeBooleanValue("linkTracking", this.getLinkTracking());
        writer.writeStringValue("text", this.getText());
        writer.writeEnumValue("type", this.getType());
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
     * Sets the id property value. The Step&apos;s id; omitted, the Step is given one
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final UUID value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the integrationId property value. The Integration the Step sends through, of the SMS Channel; null or omitted is the Channel&apos;s default
     * @param value Value to set for the integrationId property.
     */
    public void setIntegrationId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("integrationId", value);
    }
    /**
     * Sets the linkTracking property value. Whether the links of the text go out as short tracked links (ADR 0083). On when omitted.
     * @param value Value to set for the linkTracking property.
     */
    public void setLinkTracking(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("linkTracking", value);
    }
    /**
     * Sets the text property value. The text, as on a stored SMS Step: each http(s) link a short tracked link on the Tracking domain unless `linkTracking` is false; the save refuses a text over the part limit, its links counted as short links.
     * @param value Value to set for the text property.
     */
    public void setText(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("text", value);
    }
    /**
     * Sets the type property value. The type property
     * @param value Value to set for the type property.
     */
    public void setType(@jakarta.annotation.Nullable final SmsStepInputType value) {
        this.backingStore.set("type", value);
    }
}
