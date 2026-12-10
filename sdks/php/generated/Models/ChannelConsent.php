<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * A Contact's consent on one Channel it has, or had, a Destination on
*/
class ChannelConsent implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ChannelConsent and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ChannelConsent
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ChannelConsent {
        return new ChannelConsent();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the channel property value. The Channel
     * @return ChannelStateChannel|null
    */
    public function getChannel(): ?ChannelStateChannel {
        $val = $this->getBackingStore()->get('channel');
        if (is_null($val) || $val instanceof ChannelStateChannel) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channel'");
    }

    /**
     * Gets the confirmation property value. The Destination's Confirmation; null when it holds none
     * @return DestinationConfirmation|null
    */
    public function getConfirmation(): ?DestinationConfirmation {
        $val = $this->getBackingStore()->get('confirmation');
        if (is_null($val) || $val instanceof DestinationConfirmation) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'confirmation'");
    }

    /**
     * Gets the destination property value. The Destination: the lower-cased email address on `email`, the number in E.164 on `sms`, on `telegram` the Telegram user id of the chat that fares best; null when the Contact has none on the Channel now and only its history is read
     * @return ChannelConsent_destination|null
    */
    public function getDestination(): ?ChannelConsent_destination {
        $val = $this->getBackingStore()->get('destination');
        if (is_null($val) || $val instanceof ChannelConsent_destination) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'destination'");
    }

    /**
     * Gets the engagementTracking property value. The Engagement tracking consent of each of the Contact's Destinations on the Channel: on `telegram` the Telegram user of each of its chats
     * @return array<EngagementTrackingConsent>|null
    */
    public function getEngagementTracking(): ?array {
        $val = $this->getBackingStore()->get('engagementTracking');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, EngagementTrackingConsent::class);
            /** @var array<EngagementTrackingConsent>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'engagementTracking'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getEnumValue(ChannelStateChannel::class)),
            'confirmation' => fn(ParseNode $n) => $o->setConfirmation($n->getObjectValue([DestinationConfirmation::class, 'createFromDiscriminatorValue'])),
            'destination' => fn(ParseNode $n) => $o->setDestination($n->getObjectValue([ChannelConsent_destination::class, 'createFromDiscriminatorValue'])),
            'engagementTracking' => fn(ParseNode $n) => $o->setEngagementTracking($n->getCollectionOfObjectValues([EngagementTrackingConsent::class, 'createFromDiscriminatorValue'])),
            'history' => fn(ParseNode $n) => $o->setHistory($n->getCollectionOfObjectValues([DestinationConsentHistory::class, 'createFromDiscriminatorValue'])),
            'optedOutBy' => fn(ParseNode $n) => $o->setOptedOutBy($n->getObjectValue([StandingOptOut::class, 'createFromDiscriminatorValue'])),
            'optOuts' => fn(ParseNode $n) => $o->setOptOuts($n->getCollectionOfObjectValues([StandingOptOut::class, 'createFromDiscriminatorValue'])),
            'state' => fn(ParseNode $n) => $o->setState($n->getEnumValue(ChannelState::class)),
            'suppression' => fn(ParseNode $n) => $o->setSuppression($n->getObjectValue([DestinationSuppression::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the history property value. The Consent history of each Destination whose consent rows or consent Events name it, the current one first, then past ones by their latest fact
     * @return array<DestinationConsentHistory>|null
    */
    public function getHistory(): ?array {
        $val = $this->getBackingStore()->get('history');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, DestinationConsentHistory::class);
            /** @var array<DestinationConsentHistory>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'history'");
    }

    /**
     * Gets the optedOutBy property value. The opt-out that puts the Destination in `opted_out`: of `everything`, else of `broadcasts`; null in every other state
     * @return StandingOptOut|null
    */
    public function getOptedOutBy(): ?StandingOptOut {
        $val = $this->getBackingStore()->get('optedOutBy');
        if (is_null($val) || $val instanceof StandingOptOut) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'optedOutBy'");
    }

    /**
     * Gets the optOuts property value. Every opt-out that stands on the Destination, one per Sending source, whatever the state: an opt-out of one Automation is listed though the state reads `may_receive`
     * @return array<StandingOptOut>|null
    */
    public function getOptOuts(): ?array {
        $val = $this->getBackingStore()->get('optOuts');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, StandingOptOut::class);
            /** @var array<StandingOptOut>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'optOuts'");
    }

    /**
     * Gets the state property value. The Destination's standing as a Broadcast meets it; `none` on an entry of history only
     * @return ChannelState|null
    */
    public function getState(): ?ChannelState {
        $val = $this->getBackingStore()->get('state');
        if (is_null($val) || $val instanceof ChannelState) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'state'");
    }

    /**
     * Gets the suppression property value. The Suppression standing on the Destination; null when none stands
     * @return DestinationSuppression|null
    */
    public function getSuppression(): ?DestinationSuppression {
        $val = $this->getBackingStore()->get('suppression');
        if (is_null($val) || $val instanceof DestinationSuppression) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'suppression'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('channel', $this->getChannel());
        $writer->writeObjectValue('confirmation', $this->getConfirmation());
        $writer->writeObjectValue('destination', $this->getDestination());
        $writer->writeCollectionOfObjectValues('engagementTracking', $this->getEngagementTracking());
        $writer->writeCollectionOfObjectValues('history', $this->getHistory());
        $writer->writeObjectValue('optedOutBy', $this->getOptedOutBy());
        $writer->writeCollectionOfObjectValues('optOuts', $this->getOptOuts());
        $writer->writeEnumValue('state', $this->getState());
        $writer->writeObjectValue('suppression', $this->getSuppression());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the channel property value. The Channel
     * @param ChannelStateChannel|null $value Value to set for the channel property.
    */
    public function setChannel(?ChannelStateChannel $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the confirmation property value. The Destination's Confirmation; null when it holds none
     * @param DestinationConfirmation|null $value Value to set for the confirmation property.
    */
    public function setConfirmation(?DestinationConfirmation $value): void {
        $this->getBackingStore()->set('confirmation', $value);
    }

    /**
     * Sets the destination property value. The Destination: the lower-cased email address on `email`, the number in E.164 on `sms`, on `telegram` the Telegram user id of the chat that fares best; null when the Contact has none on the Channel now and only its history is read
     * @param ChannelConsent_destination|null $value Value to set for the destination property.
    */
    public function setDestination(?ChannelConsent_destination $value): void {
        $this->getBackingStore()->set('destination', $value);
    }

    /**
     * Sets the engagementTracking property value. The Engagement tracking consent of each of the Contact's Destinations on the Channel: on `telegram` the Telegram user of each of its chats
     * @param array<EngagementTrackingConsent>|null $value Value to set for the engagementTracking property.
    */
    public function setEngagementTracking(?array $value): void {
        $this->getBackingStore()->set('engagementTracking', $value);
    }

    /**
     * Sets the history property value. The Consent history of each Destination whose consent rows or consent Events name it, the current one first, then past ones by their latest fact
     * @param array<DestinationConsentHistory>|null $value Value to set for the history property.
    */
    public function setHistory(?array $value): void {
        $this->getBackingStore()->set('history', $value);
    }

    /**
     * Sets the optedOutBy property value. The opt-out that puts the Destination in `opted_out`: of `everything`, else of `broadcasts`; null in every other state
     * @param StandingOptOut|null $value Value to set for the optedOutBy property.
    */
    public function setOptedOutBy(?StandingOptOut $value): void {
        $this->getBackingStore()->set('optedOutBy', $value);
    }

    /**
     * Sets the optOuts property value. Every opt-out that stands on the Destination, one per Sending source, whatever the state: an opt-out of one Automation is listed though the state reads `may_receive`
     * @param array<StandingOptOut>|null $value Value to set for the optOuts property.
    */
    public function setOptOuts(?array $value): void {
        $this->getBackingStore()->set('optOuts', $value);
    }

    /**
     * Sets the state property value. The Destination's standing as a Broadcast meets it; `none` on an entry of history only
     * @param ChannelState|null $value Value to set for the state property.
    */
    public function setState(?ChannelState $value): void {
        $this->getBackingStore()->set('state', $value);
    }

    /**
     * Sets the suppression property value. The Suppression standing on the Destination; null when none stands
     * @param DestinationSuppression|null $value Value to set for the suppression property.
    */
    public function setSuppression(?DestinationSuppression $value): void {
        $this->getBackingStore()->set('suppression', $value);
    }

}
