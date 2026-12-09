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
 * A Workspaces physical mailing address in the layout of its country (ADR 0183).
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class PostalAddress implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link PostalAddress} and sets the default values.
     */
    public PostalAddress() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link PostalAddress}
     */
    @jakarta.annotation.Nonnull
    public static PostalAddress createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new PostalAddress();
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
     * Gets the country property value. ISO 3166-1 alpha-2 country code
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getCountry() {
        return this.backingStore.get("country");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(8);
        deserializerMap.put("country", (n) -> { this.setCountry(n.getStringValue()); });
        deserializerMap.put("line1", (n) -> { this.setLine1(n.getStringValue()); });
        deserializerMap.put("line2", (n) -> { this.setLine2(n.getStringValue()); });
        deserializerMap.put("line3", (n) -> { this.setLine3(n.getStringValue()); });
        deserializerMap.put("locality", (n) -> { this.setLocality(n.getStringValue()); });
        deserializerMap.put("postalCode", (n) -> { this.setPostalCode(n.getStringValue()); });
        deserializerMap.put("region", (n) -> { this.setRegion(n.getStringValue()); });
        deserializerMap.put("sublocality", (n) -> { this.setSublocality(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the line1 property value. First address line
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getLine1() {
        return this.backingStore.get("line1");
    }
    /**
     * Gets the line2 property value. Second address line
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getLine2() {
        return this.backingStore.get("line2");
    }
    /**
     * Gets the line3 property value. Third address line
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getLine3() {
        return this.backingStore.get("line3");
    }
    /**
     * Gets the locality property value. City or town
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getLocality() {
        return this.backingStore.get("locality");
    }
    /**
     * Gets the postalCode property value. Postal code
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getPostalCode() {
        return this.backingStore.get("postalCode");
    }
    /**
     * Gets the region property value. Region code where the country lists regions, otherwise its name
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getRegion() {
        return this.backingStore.get("region");
    }
    /**
     * Gets the sublocality property value. District or neighborhood
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSublocality() {
        return this.backingStore.get("sublocality");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("country", this.getCountry());
        writer.writeStringValue("line1", this.getLine1());
        writer.writeStringValue("line2", this.getLine2());
        writer.writeStringValue("line3", this.getLine3());
        writer.writeStringValue("locality", this.getLocality());
        writer.writeStringValue("postalCode", this.getPostalCode());
        writer.writeStringValue("region", this.getRegion());
        writer.writeStringValue("sublocality", this.getSublocality());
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
     * Sets the country property value. ISO 3166-1 alpha-2 country code
     * @param value Value to set for the country property.
     */
    public void setCountry(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("country", value);
    }
    /**
     * Sets the line1 property value. First address line
     * @param value Value to set for the line1 property.
     */
    public void setLine1(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("line1", value);
    }
    /**
     * Sets the line2 property value. Second address line
     * @param value Value to set for the line2 property.
     */
    public void setLine2(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("line2", value);
    }
    /**
     * Sets the line3 property value. Third address line
     * @param value Value to set for the line3 property.
     */
    public void setLine3(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("line3", value);
    }
    /**
     * Sets the locality property value. City or town
     * @param value Value to set for the locality property.
     */
    public void setLocality(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("locality", value);
    }
    /**
     * Sets the postalCode property value. Postal code
     * @param value Value to set for the postalCode property.
     */
    public void setPostalCode(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("postalCode", value);
    }
    /**
     * Sets the region property value. Region code where the country lists regions, otherwise its name
     * @param value Value to set for the region property.
     */
    public void setRegion(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("region", value);
    }
    /**
     * Sets the sublocality property value. District or neighborhood
     * @param value Value to set for the sublocality property.
     */
    public void setSublocality(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("sublocality", value);
    }
}
