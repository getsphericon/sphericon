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
 * An automation&apos;s unsubscribes on each Channel it sends on
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AutomationUnsubscribed implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AutomationUnsubscribed} and sets the default values.
     */
    public AutomationUnsubscribed() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AutomationUnsubscribed}
     */
    @jakarta.annotation.Nonnull
    public static AutomationUnsubscribed createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AutomationUnsubscribed();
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
     * Gets the email property value. `email.unsubscribed` Events that name the automation
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getEmail() {
        return this.backingStore.get("email");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("email", (n) -> { this.setEmail(n.getIntegerValue()); });
        deserializerMap.put("sms", (n) -> { this.setSms(n.getIntegerValue()); });
        deserializerMap.put("telegram", (n) -> { this.setTelegram(n.getIntegerValue()); });
        return deserializerMap;
    }
    /**
     * Gets the sms property value. `sms.unsubscribed` Events that name the automation
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getSms() {
        return this.backingStore.get("sms");
    }
    /**
     * Gets the telegram property value. `telegram.unsubscribed` Events that name the automation
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getTelegram() {
        return this.backingStore.get("telegram");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeIntegerValue("email", this.getEmail());
        writer.writeIntegerValue("sms", this.getSms());
        writer.writeIntegerValue("telegram", this.getTelegram());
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
     * Sets the email property value. `email.unsubscribed` Events that name the automation
     * @param value Value to set for the email property.
     */
    public void setEmail(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("email", value);
    }
    /**
     * Sets the sms property value. `sms.unsubscribed` Events that name the automation
     * @param value Value to set for the sms property.
     */
    public void setSms(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("sms", value);
    }
    /**
     * Sets the telegram property value. `telegram.unsubscribed` Events that name the automation
     * @param value Value to set for the telegram property.
     */
    public void setTelegram(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("telegram", value);
    }
}
