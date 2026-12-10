package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.time.OffsetDateTime;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * One period of the Control group, from when it was set until it was reset or turned off (nullwhile it runs): the Contacts of each side and their Orders over the period, read from the OrderMovements and never stored. A Contact counts on its side from its creation, as long as it wascreated before the period ended.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ControlGroupPeriodReport implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ControlGroupPeriodReport} and sets the default values.
     */
    public ControlGroupPeriodReport() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ControlGroupPeriodReport}
     */
    @jakarta.annotation.Nonnull
    public static ControlGroupPeriodReport createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ControlGroupPeriodReport();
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
     * Gets the controlGroupContacts property value. The Contacts in the Control group
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getControlGroupContacts() {
        return this.backingStore.get("controlGroupContacts");
    }
    /**
     * Gets the endedAt property value. When it ended; null for the period that runs now
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getEndedAt() {
        return this.backingStore.get("endedAt");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(9);
        deserializerMap.put("controlGroupContacts", (n) -> { this.setControlGroupContacts(n.getIntegerValue()); });
        deserializerMap.put("endedAt", (n) -> { this.setEndedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("orderingShare", (n) -> { this.setOrderingShare(n.getObjectValue(ControlGroupComparison::createFromDiscriminatorValue)); });
        deserializerMap.put("ordersPerContact", (n) -> { this.setOrdersPerContact(n.getObjectValue(ControlGroupComparison::createFromDiscriminatorValue)); });
        deserializerMap.put("reportingCurrency", (n) -> { this.setReportingCurrency(n.getObjectValue(CurrencyCode::createFromDiscriminatorValue)); });
        deserializerMap.put("restContacts", (n) -> { this.setRestContacts(n.getIntegerValue()); });
        deserializerMap.put("revenuePerContact", (n) -> { this.setRevenuePerContact(n.getObjectValue(ControlGroupComparison::createFromDiscriminatorValue)); });
        deserializerMap.put("share", (n) -> { this.setShare(n.getIntegerValue()); });
        deserializerMap.put("startedAt", (n) -> { this.setStartedAt(n.getOffsetDateTimeValue()); });
        return deserializerMap;
    }
    /**
     * Gets the orderingShare property value. The share of the Contacts with at least one Order completed in the period, 0 to 1
     * @return a {@link ControlGroupComparison}
     */
    @jakarta.annotation.Nullable
    public ControlGroupComparison getOrderingShare() {
        return this.backingStore.get("orderingShare");
    }
    /**
     * Gets the ordersPerContact property value. Orders completed in the period per Contact
     * @return a {@link ControlGroupComparison}
     */
    @jakarta.annotation.Nullable
    public ControlGroupComparison getOrdersPerContact() {
        return this.backingStore.get("ordersPerContact");
    }
    /**
     * Gets the reportingCurrency property value. The Reporting currency the revenue is in; null until the first Order or an owner or adminsets it, and every revenue figure is zero until then
     * @return a {@link CurrencyCode}
     */
    @jakarta.annotation.Nullable
    public CurrencyCode getReportingCurrency() {
        return this.backingStore.get("reportingCurrency");
    }
    /**
     * Gets the restContacts property value. Every other Contact
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getRestContacts() {
        return this.backingStore.get("restContacts");
    }
    /**
     * Gets the revenuePerContact property value. Net revenue per Contact of the Orders&apos; Movements in the period, in the minor unit of theReporting currency (cents for USD); Orders in another currency count nowhere
     * @return a {@link ControlGroupComparison}
     */
    @jakarta.annotation.Nullable
    public ControlGroupComparison getRevenuePerContact() {
        return this.backingStore.get("revenuePerContact");
    }
    /**
     * Gets the share property value. The percentage of the Contacts it held back
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getShare() {
        return this.backingStore.get("share");
    }
    /**
     * Gets the startedAt property value. When the period began
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getStartedAt() {
        return this.backingStore.get("startedAt");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeIntegerValue("controlGroupContacts", this.getControlGroupContacts());
        writer.writeObjectValue("endedAt", this.getEndedAt());
        writer.writeObjectValue("orderingShare", this.getOrderingShare());
        writer.writeObjectValue("ordersPerContact", this.getOrdersPerContact());
        writer.writeObjectValue("reportingCurrency", this.getReportingCurrency());
        writer.writeIntegerValue("restContacts", this.getRestContacts());
        writer.writeObjectValue("revenuePerContact", this.getRevenuePerContact());
        writer.writeIntegerValue("share", this.getShare());
        writer.writeOffsetDateTimeValue("startedAt", this.getStartedAt());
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
     * Sets the controlGroupContacts property value. The Contacts in the Control group
     * @param value Value to set for the controlGroupContacts property.
     */
    public void setControlGroupContacts(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("controlGroupContacts", value);
    }
    /**
     * Sets the endedAt property value. When it ended; null for the period that runs now
     * @param value Value to set for the endedAt property.
     */
    public void setEndedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("endedAt", value);
    }
    /**
     * Sets the orderingShare property value. The share of the Contacts with at least one Order completed in the period, 0 to 1
     * @param value Value to set for the orderingShare property.
     */
    public void setOrderingShare(@jakarta.annotation.Nullable final ControlGroupComparison value) {
        this.backingStore.set("orderingShare", value);
    }
    /**
     * Sets the ordersPerContact property value. Orders completed in the period per Contact
     * @param value Value to set for the ordersPerContact property.
     */
    public void setOrdersPerContact(@jakarta.annotation.Nullable final ControlGroupComparison value) {
        this.backingStore.set("ordersPerContact", value);
    }
    /**
     * Sets the reportingCurrency property value. The Reporting currency the revenue is in; null until the first Order or an owner or adminsets it, and every revenue figure is zero until then
     * @param value Value to set for the reportingCurrency property.
     */
    public void setReportingCurrency(@jakarta.annotation.Nullable final CurrencyCode value) {
        this.backingStore.set("reportingCurrency", value);
    }
    /**
     * Sets the restContacts property value. Every other Contact
     * @param value Value to set for the restContacts property.
     */
    public void setRestContacts(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("restContacts", value);
    }
    /**
     * Sets the revenuePerContact property value. Net revenue per Contact of the Orders&apos; Movements in the period, in the minor unit of theReporting currency (cents for USD); Orders in another currency count nowhere
     * @param value Value to set for the revenuePerContact property.
     */
    public void setRevenuePerContact(@jakarta.annotation.Nullable final ControlGroupComparison value) {
        this.backingStore.set("revenuePerContact", value);
    }
    /**
     * Sets the share property value. The percentage of the Contacts it held back
     * @param value Value to set for the share property.
     */
    public void setShare(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("share", value);
    }
    /**
     * Sets the startedAt property value. When the period began
     * @param value Value to set for the startedAt property.
     */
    public void setStartedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("startedAt", value);
    }
}
