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
 * A host a message reaches or an HTTP call is made to, or a link whose host is decided per recipient (ADR 0132)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ReviewHost implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ReviewHost} and sets the default values.
     */
    public ReviewHost() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ReviewHost}
     */
    @jakarta.annotation.Nonnull
    public static ReviewHost createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ReviewHost();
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("host", (n) -> { this.setHost(n.getStringValue()); });
        deserializerMap.put("new", (n) -> { this.setNew(n.getBooleanValue()); });
        deserializerMap.put("url", (n) -> { this.setUrl(n.getStringValue()); });
        deserializerMap.put("uses", (n) -> { this.setUses(n.getCollectionOfEnumValues(HostUse::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the host property value. The host: lower case, in its ASCII form, without a port; absent for a link whose host is decided per recipient
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getHost() {
        return this.backingStore.get("host");
    }
    /**
     * Gets the new property value. Whether the Workspace never sent to the host in a send a person confirmed, and it is none of its Sending or Tracking domains; false for a link whose host is decided per recipient
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getNew() {
        return this.backingStore.get("new");
    }
    /**
     * Gets the url property value. The URL as written, with its merge tag, for a link whose host is decided per recipient; absent for a host
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getUrl() {
        return this.backingStore.get("url");
    }
    /**
     * Gets the uses property value. What uses the host: a link, an image, an HTTP call, or several of them
     * @return a {@link java.util.List<HostUse>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<HostUse> getUses() {
        return this.backingStore.get("uses");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("host", this.getHost());
        writer.writeBooleanValue("new", this.getNew());
        writer.writeStringValue("url", this.getUrl());
        writer.writeCollectionOfEnumValues("uses", this.getUses());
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
     * Sets the host property value. The host: lower case, in its ASCII form, without a port; absent for a link whose host is decided per recipient
     * @param value Value to set for the host property.
     */
    public void setHost(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("host", value);
    }
    /**
     * Sets the new property value. Whether the Workspace never sent to the host in a send a person confirmed, and it is none of its Sending or Tracking domains; false for a link whose host is decided per recipient
     * @param value Value to set for the new property.
     */
    public void setNew(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("new", value);
    }
    /**
     * Sets the url property value. The URL as written, with its merge tag, for a link whose host is decided per recipient; absent for a host
     * @param value Value to set for the url property.
     */
    public void setUrl(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("url", value);
    }
    /**
     * Sets the uses property value. What uses the host: a link, an image, an HTTP call, or several of them
     * @param value Value to set for the uses property.
     */
    public void setUses(@jakarta.annotation.Nullable final java.util.List<HostUse> value) {
        this.backingStore.set("uses", value);
    }
}
