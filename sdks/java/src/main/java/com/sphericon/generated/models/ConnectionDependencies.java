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
 * Dependencies that prevent removal of the Connection.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ConnectionDependencies implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ConnectionDependencies} and sets the default values.
     */
    public ConnectionDependencies() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ConnectionDependencies}
     */
    @jakarta.annotation.Nonnull
    public static ConnectionDependencies createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ConnectionDependencies();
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
        deserializerMap.put("senders", (n) -> { this.setSenders(n.getCollectionOfObjectValues(ConnectionSender::createFromDiscriminatorValue)); });
        deserializerMap.put("topicSubscriptions", (n) -> { this.setTopicSubscriptions(n.getBooleanValue()); });
        return deserializerMap;
    }
    /**
     * Gets the senders property value. The senders property
     * @return a {@link java.util.List<ConnectionSender>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<ConnectionSender> getSenders() {
        return this.backingStore.get("senders");
    }
    /**
     * Gets the topicSubscriptions property value. Topic subscriptions must be released before the Connection can be removed.
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getTopicSubscriptions() {
        return this.backingStore.get("topicSubscriptions");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeCollectionOfObjectValues("senders", this.getSenders());
        writer.writeBooleanValue("topicSubscriptions", this.getTopicSubscriptions());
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
     * Sets the senders property value. The senders property
     * @param value Value to set for the senders property.
     */
    public void setSenders(@jakarta.annotation.Nullable final java.util.List<ConnectionSender> value) {
        this.backingStore.set("senders", value);
    }
    /**
     * Sets the topicSubscriptions property value. Topic subscriptions must be released before the Connection can be removed.
     * @param value Value to set for the topicSubscriptions property.
     */
    public void setTopicSubscriptions(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("topicSubscriptions", value);
    }
}
