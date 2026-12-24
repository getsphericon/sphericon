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
 * A sender whose Connection is the one being created with it.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class FirstSenderConfigInput implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link FirstSenderConfigInput} and sets the default values.
     */
    public FirstSenderConfigInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link FirstSenderConfigInput}
     */
    @jakarta.annotation.Nonnull
    public static FirstSenderConfigInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new FirstSenderConfigInput();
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
     * Gets the channel property value. The Channel the sender sends on.
     * @return a {@link IntegrationChannel}
     */
    @jakarta.annotation.Nullable
    public IntegrationChannel getChannel() {
        return this.backingStore.get("channel");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(IntegrationChannel::forValue)); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(FirstSenderConfigInputKind::forValue)); });
        deserializerMap.put("providerId", (n) -> { this.setProviderId(n.getStringValue()); });
        deserializerMap.put("values", (n) -> { this.setValues(n.getObjectValue(SenderValues::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link FirstSenderConfigInputKind}
     */
    @jakarta.annotation.Nullable
    public FirstSenderConfigInputKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the providerId property value. The Provider&apos;s id, as the provider catalog names it.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getProviderId() {
        return this.backingStore.get("providerId");
    }
    /**
     * Gets the values property value. The sender&apos;s fields, each a string, as the use schema for the Channel&apos;s Capability describes them. A refused value is reported at `config.values.&lt;property&gt;`. A read leaves out the secrets (`writeOnly` in the schema); an edit that leaves one blank keeps the saved one.
     * @return a {@link SenderValues}
     */
    @jakarta.annotation.Nullable
    public SenderValues getValues() {
        return this.backingStore.get("values");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("channel", this.getChannel());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeStringValue("providerId", this.getProviderId());
        writer.writeObjectValue("values", this.getValues());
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
     * Sets the channel property value. The Channel the sender sends on.
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final IntegrationChannel value) {
        this.backingStore.set("channel", value);
    }
    /**
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final FirstSenderConfigInputKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the providerId property value. The Provider&apos;s id, as the provider catalog names it.
     * @param value Value to set for the providerId property.
     */
    public void setProviderId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("providerId", value);
    }
    /**
     * Sets the values property value. The sender&apos;s fields, each a string, as the use schema for the Channel&apos;s Capability describes them. A refused value is reported at `config.values.&lt;property&gt;`. A read leaves out the secrets (`writeOnly` in the schema); an edit that leaves one blank keeps the saved one.
     * @param value Value to set for the values property.
     */
    public void setValues(@jakarta.annotation.Nullable final SenderValues value) {
        this.backingStore.set("values", value);
    }
}
