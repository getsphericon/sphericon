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
 * Search the available sender resources on this account.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ConnectionOptionsInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ConnectionOptionsInput} and sets the default values.
     */
    public ConnectionOptionsInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ConnectionOptionsInput}
     */
    @jakarta.annotation.Nonnull
    public static ConnectionOptionsInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ConnectionOptionsInput();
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
     * Gets the channel property value. The Channel whose sender settings declare this option.
     * @return a {@link IntegrationChannel}
     */
    @jakarta.annotation.Nullable
    public IntegrationChannel getChannel() {
        return this.backingStore.get("channel");
    }
    /**
     * Gets the dependencies property value. The upstream settings that determine the available resources.
     * @return a {@link IntegrationOptionDependencies}
     */
    @jakarta.annotation.Nullable
    public IntegrationOptionDependencies getDependencies() {
        return this.backingStore.get("dependencies");
    }
    /**
     * Gets the field property value. The property in the Channel&apos;s sender schema that declares the source.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getField() {
        return this.backingStore.get("field");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(5);
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(IntegrationChannel::forValue)); });
        deserializerMap.put("dependencies", (n) -> { this.setDependencies(n.getObjectValue(IntegrationOptionDependencies::createFromDiscriminatorValue)); });
        deserializerMap.put("field", (n) -> { this.setField(n.getStringValue()); });
        deserializerMap.put("pageToken", (n) -> { this.setPageToken(n.getStringValue()); });
        deserializerMap.put("search", (n) -> { this.setSearch(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the pageToken property value. The pageToken property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getPageToken() {
        return this.backingStore.get("pageToken");
    }
    /**
     * Gets the search property value. The search property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSearch() {
        return this.backingStore.get("search");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("channel", this.getChannel());
        writer.writeObjectValue("dependencies", this.getDependencies());
        writer.writeStringValue("field", this.getField());
        writer.writeStringValue("pageToken", this.getPageToken());
        writer.writeStringValue("search", this.getSearch());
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
     * Sets the channel property value. The Channel whose sender settings declare this option.
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final IntegrationChannel value) {
        this.backingStore.set("channel", value);
    }
    /**
     * Sets the dependencies property value. The upstream settings that determine the available resources.
     * @param value Value to set for the dependencies property.
     */
    public void setDependencies(@jakarta.annotation.Nullable final IntegrationOptionDependencies value) {
        this.backingStore.set("dependencies", value);
    }
    /**
     * Sets the field property value. The property in the Channel&apos;s sender schema that declares the source.
     * @param value Value to set for the field property.
     */
    public void setField(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("field", value);
    }
    /**
     * Sets the pageToken property value. The pageToken property
     * @param value Value to set for the pageToken property.
     */
    public void setPageToken(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("pageToken", value);
    }
    /**
     * Sets the search property value. The search property
     * @param value Value to set for the search property.
     */
    public void setSearch(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("search", value);
    }
}
