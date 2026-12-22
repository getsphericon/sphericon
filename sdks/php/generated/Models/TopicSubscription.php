<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * The desired settings and last confirmed state of a topic.
*/
class TopicSubscription implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new TopicSubscription and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return TopicSubscription
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): TopicSubscription {
        return new TopicSubscription();
    }

    /**
     * Gets the active property value. The active property
     * @return bool|null
    */
    public function getActive(): ?bool {
        $val = $this->getBackingStore()->get('active');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'active'");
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
     * Gets the canActivate property value. The canActivate property
     * @return bool|null
    */
    public function getCanActivate(): ?bool {
        $val = $this->getBackingStore()->get('canActivate');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'canActivate'");
    }

    /**
     * Gets the canRemove property value. The canRemove property
     * @return bool|null
    */
    public function getCanRemove(): ?bool {
        $val = $this->getBackingStore()->get('canRemove');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'canRemove'");
    }

    /**
     * Gets the desiredActive property value. The desiredActive property
     * @return bool|null
    */
    public function getDesiredActive(): ?bool {
        $val = $this->getBackingStore()->get('desiredActive');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'desiredActive'");
    }

    /**
     * Gets the displayName property value. The displayName property
     * @return string|null
    */
    public function getDisplayName(): ?string {
        $val = $this->getBackingStore()->get('displayName');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'displayName'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'active' => fn(ParseNode $n) => $o->setActive($n->getBooleanValue()),
            'canActivate' => fn(ParseNode $n) => $o->setCanActivate($n->getBooleanValue()),
            'canRemove' => fn(ParseNode $n) => $o->setCanRemove($n->getBooleanValue()),
            'desiredActive' => fn(ParseNode $n) => $o->setDesiredActive($n->getBooleanValue()),
            'displayName' => fn(ParseNode $n) => $o->setDisplayName($n->getStringValue()),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'issue' => fn(ParseNode $n) => $o->setIssue($n->getEnumValue(ConnectionCheckIssue::class)),
            'offered' => fn(ParseNode $n) => $o->setOffered($n->getBooleanValue()),
            'parameters' => fn(ParseNode $n) => $o->setParameters($n->getObjectValue([ConnectionSettings::class, 'createFromDiscriminatorValue'])),
            'parametersSchema' => fn(ParseNode $n) => $o->setParametersSchema($n->getStringValue()),
            'state' => fn(ParseNode $n) => $o->setState($n->getEnumValue(TopicSubscriptionState::class)),
        ];
    }

    /**
     * Gets the id property value. The id property
     * @return string|null
    */
    public function getId(): ?string {
        $val = $this->getBackingStore()->get('id');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'id'");
    }

    /**
     * Gets the issue property value. What an account check found standing in the account's way.
     * @return ConnectionCheckIssue|null
    */
    public function getIssue(): ?ConnectionCheckIssue {
        $val = $this->getBackingStore()->get('issue');
        if (is_null($val) || $val instanceof ConnectionCheckIssue) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'issue'");
    }

    /**
     * Gets the offered property value. False when the service no longer offers the topic: it cannot be changed, only removed here,and the service may keep the registration it made.
     * @return bool|null
    */
    public function getOffered(): ?bool {
        $val = $this->getBackingStore()->get('offered');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'offered'");
    }

    /**
     * Gets the parameters property value. Write-only account settings. Field names come from the installed Provider manifest.
     * @return ConnectionSettings|null
    */
    public function getParameters(): ?ConnectionSettings {
        $val = $this->getBackingStore()->get('parameters');
        if (is_null($val) || $val instanceof ConnectionSettings) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'parameters'");
    }

    /**
     * Gets the parametersSchema property value. The parametersSchema property
     * @return string|null
    */
    public function getParametersSchema(): ?string {
        $val = $this->getBackingStore()->get('parametersSchema');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'parametersSchema'");
    }

    /**
     * Gets the state property value. The state property
     * @return TopicSubscriptionState|null
    */
    public function getState(): ?TopicSubscriptionState {
        $val = $this->getBackingStore()->get('state');
        if (is_null($val) || $val instanceof TopicSubscriptionState) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'state'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeBooleanValue('active', $this->getActive());
        $writer->writeBooleanValue('canActivate', $this->getCanActivate());
        $writer->writeBooleanValue('canRemove', $this->getCanRemove());
        $writer->writeBooleanValue('desiredActive', $this->getDesiredActive());
        $writer->writeStringValue('displayName', $this->getDisplayName());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeEnumValue('issue', $this->getIssue());
        $writer->writeBooleanValue('offered', $this->getOffered());
        $writer->writeObjectValue('parameters', $this->getParameters());
        $writer->writeStringValue('parametersSchema', $this->getParametersSchema());
        $writer->writeEnumValue('state', $this->getState());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the active property value. The active property
     * @param bool|null $value Value to set for the active property.
    */
    public function setActive(?bool $value): void {
        $this->getBackingStore()->set('active', $value);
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
     * Sets the canActivate property value. The canActivate property
     * @param bool|null $value Value to set for the canActivate property.
    */
    public function setCanActivate(?bool $value): void {
        $this->getBackingStore()->set('canActivate', $value);
    }

    /**
     * Sets the canRemove property value. The canRemove property
     * @param bool|null $value Value to set for the canRemove property.
    */
    public function setCanRemove(?bool $value): void {
        $this->getBackingStore()->set('canRemove', $value);
    }

    /**
     * Sets the desiredActive property value. The desiredActive property
     * @param bool|null $value Value to set for the desiredActive property.
    */
    public function setDesiredActive(?bool $value): void {
        $this->getBackingStore()->set('desiredActive', $value);
    }

    /**
     * Sets the displayName property value. The displayName property
     * @param string|null $value Value to set for the displayName property.
    */
    public function setDisplayName(?string $value): void {
        $this->getBackingStore()->set('displayName', $value);
    }

    /**
     * Sets the id property value. The id property
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the issue property value. What an account check found standing in the account's way.
     * @param ConnectionCheckIssue|null $value Value to set for the issue property.
    */
    public function setIssue(?ConnectionCheckIssue $value): void {
        $this->getBackingStore()->set('issue', $value);
    }

    /**
     * Sets the offered property value. False when the service no longer offers the topic: it cannot be changed, only removed here,and the service may keep the registration it made.
     * @param bool|null $value Value to set for the offered property.
    */
    public function setOffered(?bool $value): void {
        $this->getBackingStore()->set('offered', $value);
    }

    /**
     * Sets the parameters property value. Write-only account settings. Field names come from the installed Provider manifest.
     * @param ConnectionSettings|null $value Value to set for the parameters property.
    */
    public function setParameters(?ConnectionSettings $value): void {
        $this->getBackingStore()->set('parameters', $value);
    }

    /**
     * Sets the parametersSchema property value. The parametersSchema property
     * @param string|null $value Value to set for the parametersSchema property.
    */
    public function setParametersSchema(?string $value): void {
        $this->getBackingStore()->set('parametersSchema', $value);
    }

    /**
     * Sets the state property value. The state property
     * @param TopicSubscriptionState|null $value Value to set for the state property.
    */
    public function setState(?TopicSubscriptionState $value): void {
        $this->getBackingStore()->set('state', $value);
    }

}
