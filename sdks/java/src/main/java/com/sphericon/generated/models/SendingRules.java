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
 * The Workspace&apos;s sending rules: its Frequency caps and its Sending windows. A new Workspace hasthree marketing texts per 1440 minutes on SMS and an SMS window of 8:00 to 20:00 every day. TheWorkspace answers for its compliance: the app keeps no table of laws, and the defaults are notlegal advice.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SendingRules implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SendingRules} and sets the default values.
     */
    public SendingRules() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SendingRules}
     */
    @jakarta.annotation.Nonnull
    public static SendingRules createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new SendingRules();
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(2);
        deserializerMap.put("frequencyCaps", (n) -> { this.setFrequencyCaps(n.getCollectionOfObjectValues(FrequencyCap::createFromDiscriminatorValue)); });
        deserializerMap.put("sendingWindows", (n) -> { this.setSendingWindows(n.getCollectionOfObjectValues(SendingWindow::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the frequencyCaps property value. The Frequency caps
     * @return a {@link java.util.List<FrequencyCap>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<FrequencyCap> getFrequencyCaps() {
        return this.backingStore.get("frequencyCaps");
    }
    /**
     * Gets the sendingWindows property value. The Sending windows
     * @return a {@link java.util.List<SendingWindow>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<SendingWindow> getSendingWindows() {
        return this.backingStore.get("sendingWindows");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeCollectionOfObjectValues("frequencyCaps", this.getFrequencyCaps());
        writer.writeCollectionOfObjectValues("sendingWindows", this.getSendingWindows());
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
     * Sets the frequencyCaps property value. The Frequency caps
     * @param value Value to set for the frequencyCaps property.
     */
    public void setFrequencyCaps(@jakarta.annotation.Nullable final java.util.List<FrequencyCap> value) {
        this.backingStore.set("frequencyCaps", value);
    }
    /**
     * Sets the sendingWindows property value. The Sending windows
     * @param value Value to set for the sendingWindows property.
     */
    public void setSendingWindows(@jakarta.annotation.Nullable final java.util.List<SendingWindow> value) {
        this.backingStore.set("sendingWindows", value);
    }
}
